package coursemapper

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultOCRMaxPages bounds how many leading pages are rendered and OCR'd
	// when a PDF has no extractable text layer. 24 pages covers the full front
	// matter and multi-page table of contents of long textbooks (such as
	// 1,000+ page engineering mathematics books) as well as entire scanned
	// syllabi, while keeping extraction fast on small containers.
	DefaultOCRMaxPages = 24
	ocrRenderDPI       = 150
	ocrTotalTimeout    = 45 * time.Second
	ocrWorkers         = 4
	ocrMaxOutputBytes  = 2 << 20
)

var (
	pdfInfoPagesRE     = regexp.MustCompile(`(?im)^Pages:\s+(\d+)\s*$`)
	pdfInfoEncryptedRE = regexp.MustCompile(`(?im)^Encrypted:\s+yes\b`)
	ocrPageFilenameRE  = regexp.MustCompile(`(\d+)\.png$`)
)

func ocrDisabledByEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MATHUA_COURSE_MAPPER_OCR"))) {
	case "0", "false", "off", "no":
		return true
	}
	return false
}

func popplerAvailable() bool {
	_, err := exec.LookPath("pdftotext")
	return err == nil
}

func ocrToolsAvailable() bool {
	if ocrDisabledByEnv() {
		return false
	}
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return false
	}
	if _, err := exec.LookPath("tesseract"); err != nil {
		return false
	}
	return true
}

// pdfInfoInspect queries poppler's pdfinfo as a fallback when the pure-Go PDF
// parser cannot open a newer PDF xref stream.
func pdfInfoInspect(data []byte) (pages int, encrypted bool, ok bool) {
	if _, err := exec.LookPath("pdfinfo"); err != nil {
		return 0, false, false
	}
	file, err := os.CreateTemp("", "mathua-pdfinfo-*.pdf")
	if err != nil {
		return 0, false, false
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return 0, false, false
	}
	if err := file.Close(); err != nil {
		return 0, false, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "pdfinfo", name).CombinedOutput()
	if err != nil && len(out) == 0 {
		return 0, false, false
	}
	if pdfInfoEncryptedRE.Match(out) {
		return 0, true, true
	}
	if m := pdfInfoPagesRE.FindSubmatch(out); m != nil {
		if n, convErr := strconv.Atoi(string(m[1])); convErr == nil && n > 0 {
			return n, false, true
		}
	}
	return 0, false, false
}

// ocrPDFPages renders up to DefaultOCRMaxPages leading pages of a scanned PDF
// with pdftoppm and runs tesseract in bounded parallel workers. It returns
// (pages, true) when OCR ran (even if pages were blank) and (nil, false) when
// OCR tools are unavailable or disabled.
func ocrPDFPages(data []byte, maxPages int) ([]PageText, bool) {
	if !ocrToolsAvailable() {
		return nil, false
	}
	limit := maxPages
	if limit <= 0 || limit > DefaultOCRMaxPages {
		limit = DefaultOCRMaxPages
	}

	dir, err := os.MkdirTemp("", "mathua-ocr-*")
	if err != nil {
		return nil, false
	}
	defer os.RemoveAll(dir)

	pdfPath := filepath.Join(dir, "input.pdf")
	if err := os.WriteFile(pdfPath, data, 0o600); err != nil {
		return nil, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), ocrTotalTimeout)
	defer cancel()

	prefix := filepath.Join(dir, "page")
	renderCmd := exec.CommandContext(
		ctx,
		"pdftoppm",
		"-png",
		"-gray",
		"-r", strconv.Itoa(ocrRenderDPI),
		"-f", "1",
		"-l", strconv.Itoa(limit),
		pdfPath,
		prefix,
	)
	if err := renderCmd.Run(); err != nil {
		// Some scanned PDFs have non-fatal JPEG marker warnings while still
		// writing PNGs; only bail if no rendered images exist.
		matches, _ := filepath.Glob(filepath.Join(dir, "page-*.png"))
		if len(matches) == 0 {
			return nil, true
		}
	}

	imgFiles, err := filepath.Glob(filepath.Join(dir, "page-*.png"))
	if err != nil || len(imgFiles) == 0 {
		return nil, true
	}
	sort.Strings(imgFiles)

	type ocrJob struct {
		page int
		path string
	}
	jobs := make([]ocrJob, 0, len(imgFiles))
	for i, imgPath := range imgFiles {
		pageNum := i + 1
		if m := ocrPageFilenameRE.FindStringSubmatch(filepath.Base(imgPath)); m != nil {
			if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > 0 {
				pageNum = n
			}
		}
		jobs = append(jobs, ocrJob{page: pageNum, path: imgPath})
	}

	results := make([]PageText, len(jobs))
	sem := make(chan struct{}, ocrWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	totalBytes := 0

	for idx, job := range jobs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, j ocrJob) {
			defer wg.Done()
			defer func() { <-sem }()

			mu.Lock()
			overCap := totalBytes >= ocrMaxOutputBytes
			mu.Unlock()
			if overCap || ctx.Err() != nil {
				return
			}

			var outBuf bytes.Buffer
			cmd := exec.CommandContext(ctx, "tesseract", j.path, "stdout", "--psm", "6", "-l", "eng")
			cmd.Stdout = &outBuf
			if runErr := cmd.Run(); runErr != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return
			}
			text := strings.TrimSpace(normaliseUnicode(outBuf.String()))
			if text == "" {
				return
			}

			mu.Lock()
			remaining := ocrMaxOutputBytes - totalBytes
			if remaining > 0 {
				if len(text) > remaining {
					text = clipTextAtBoundary(text, remaining)
				}
				totalBytes += len(text)
				results[i] = PageText{Page: j.page, Text: text}
			}
			mu.Unlock()
		}(idx, job)
	}
	wg.Wait()

	out := make([]PageText, 0, len(results))
	for _, p := range results {
		if strings.TrimSpace(p.Text) != "" {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Page < out[j].Page })
	return out, true
}

// blocksFromPages converts OCR-extracted pages into structural blocks so
// analyseBlocks can infer document metadata, headings and sections.
func blocksFromPages(pages []PageText) []block {
	var blocks []block
	for _, page := range pages {
		for _, raw := range strings.Split(page.Text, "\n") {
			line := strings.TrimSpace(raw)
			if line == "" {
				continue
			}
			kind := blockParagraph
			level := 0
			if isStructuralHeading(line) {
				kind = blockHeading
				level = 1
			}
			blocks = append(blocks, block{
				kind:   kind,
				text:   line,
				level:  level,
				page:   page.Page,
				source: "p." + strconv.Itoa(page.Page),
			})
		}
	}
	return blocks
}
