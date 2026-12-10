package extract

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
	"unicode"
)

const (
	defaultOCRMaxPages = 24
	ocrRenderDPI       = 150
	ocrTotalTimeout    = 45 * time.Second
	ocrWorkers         = 4
)

var (
	pdfInfoPagesRE     = regexp.MustCompile(`(?im)^Pages:\s+(\d+)\s*$`)
	pdfInfoEncryptedRE = regexp.MustCompile(`(?im)^Encrypted:\s+yes\b`)
	ocrPageNumRE       = regexp.MustCompile(`(\d+)\.png$`)
)

func ocrDisabledByEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MATHUA_COURSE_MAPPER_OCR"))) {
	case "0", "false", "off", "no":
		return true
	}
	return false
}

func popplerInstalled() bool {
	_, err := exec.LookPath("pdftotext")
	return err == nil
}

func ocrToolsInstalled() bool {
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

func pdfInfoInspect(data []byte) (pages int, encrypted bool, ok bool) {
	if _, err := exec.LookPath("pdfinfo"); err != nil {
		return 0, false, false
	}
	tmp, err := os.CreateTemp("", "mathua-extract-info-*.pdf")
	if err != nil {
		return 0, false, false
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return 0, false, false
	}
	if err := tmp.Close(); err != nil {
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

// hasReadableExtractedPages distinguishes genuinely readable text from empty
// scans or multi-page scanned PDFs that carry only a stray watermark/signature
// word (such as "ephraim" or "Scanned by CamScanner").
func hasReadableExtractedPages(pages []Page, scannedPageCount int) bool {
	if len(pages) == 0 {
		return false
	}
	words3 := 0
	letters := 0
	runLen := 0
	for _, p := range pages {
		for _, r := range p.Text {
			if unicode.IsLetter(r) {
				letters++
				runLen++
			} else {
				if runLen >= 3 {
					words3++
				}
				runLen = 0
			}
		}
		if runLen >= 3 {
			words3++
		}
		runLen = 0
	}
	if letters < 3 {
		return false
	}
	if scannedPageCount >= 4 && len(pages)*3 <= scannedPageCount && words3 < 12 {
		return false
	}
	return true
}

// extractPDFWithOCR renders up to defaultOCRMaxPages leading pages of a scanned
// PDF with pdftoppm and runs tesseract across bounded parallel workers.
func extractPDFWithOCR(data []byte, maxPages int, maxBytes int) ([]Page, bool) {
	if !ocrToolsInstalled() {
		return nil, false
	}
	limit := maxPages
	if limit <= 0 || limit > defaultOCRMaxPages {
		limit = defaultOCRMaxPages
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxTextBytes
	}

	dir, err := os.MkdirTemp("", "mathua-extract-ocr-*")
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

	type job struct {
		page int
		path string
	}
	jobs := make([]job, 0, len(imgFiles))
	for i, imgPath := range imgFiles {
		pageNum := i + 1
		if m := ocrPageNumRE.FindStringSubmatch(filepath.Base(imgPath)); m != nil {
			if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > 0 {
				pageNum = n
			}
		}
		jobs = append(jobs, job{page: pageNum, path: imgPath})
	}

	results := make([]Page, len(jobs))
	sem := make(chan struct{}, ocrWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	totalBytes := 0

	for idx, j := range jobs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, item job) {
			defer wg.Done()
			defer func() { <-sem }()

			mu.Lock()
			overCap := totalBytes >= maxBytes
			mu.Unlock()
			if overCap || ctx.Err() != nil {
				return
			}

			var outBuf bytes.Buffer
			cmd := exec.CommandContext(ctx, "tesseract", item.path, "stdout", "--psm", "6", "-l", "eng")
			cmd.Stdout = &outBuf
			if runErr := cmd.Run(); runErr != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return
			}
			text := normalisePDFLayout(outBuf.String())
			if text == "" {
				return
			}

			mu.Lock()
			if totalBytes+len(text) <= maxBytes {
				totalBytes += len(text)
				results[i] = newPage(item.page, "", text)
			}
			mu.Unlock()
		}(idx, j)
	}
	wg.Wait()

	out := make([]Page, 0, len(results))
	for _, p := range results {
		if p.Text != "" {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, true
}
