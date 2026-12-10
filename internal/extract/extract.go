// Package extract turns a stored document into citable text. It produces one
// Page per PDF page, or one Page per heading section for formats that do not
// paginate, and it records the algorithm version beside the result so a later
// extraction is a new version rather than an edit of the old one.
//
// The package reads bytes only. It does not fetch a document, decide whether an
// extraction is due or store its output; the caller owns those decisions. It
// never executes macros, embedded scripts or external references.
package extract

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

const (
	// Version names the extraction rules. It changes when the output would
	// differ for the same bytes, so a stored version always explains its text.
	Version = "mathua-extract/1"

	// DefaultMaxPages bounds the work one document can cause. A course outline
	// is tens of pages; a thousand-page file is not an outline.
	DefaultMaxPages = 500

	// DefaultMaxTextBytes bounds the total text one extraction may hold.
	DefaultMaxTextBytes = 8 << 20

	maxDOCXPart = 64 << 20
)

var (
	// ErrEmpty means the input has no bytes.
	ErrEmpty = errors.New("extract: the document is empty")
	// ErrUnsupported means the content type is not one this package reads.
	ErrUnsupported = errors.New("extract: unsupported document type")
	// ErrEncrypted means the PDF needs a password.
	ErrEncrypted = errors.New("extract: the PDF is encrypted")
	// ErrNeedsOCR means the PDF has no embedded text.
	ErrNeedsOCR = errors.New("extract: the document has no embedded text")
	// ErrTooManyPages means the document exceeds the page limit.
	ErrTooManyPages = errors.New("extract: the document has too many pages")
	// ErrTooLarge means the extracted text exceeds the byte limit.
	ErrTooLarge = errors.New("extract: the extracted text is too large")
)

// Page is one citable unit. Number is the 1-based PDF page and is 0 when the
// format has no pages; Ordinal is always 1-based and is what a citation uses
// when Number is 0. SHA256 covers Text, so a citation can be checked against
// the text it names.
type Page struct {
	Number  int    `json:"number"`
	Ordinal int    `json:"ordinal"`
	Heading string `json:"heading,omitempty"`
	Text    string `json:"text"`
	SHA256  string `json:"sha256"`
}

// Result is one extraction. PageCount is the source's page count when the
// format paginates and the number of sections otherwise.
type Result struct {
	Pages       []Page   `json:"pages"`
	PageCount   int      `json:"page_count"`
	ContentType string   `json:"content_type"`
	Version     string   `json:"version"`
	Warnings    []string `json:"warnings,omitempty"`
}

// Limits bounds one extraction. A zero field takes the package default.
type Limits struct {
	MaxPages     int
	MaxTextBytes int
}

func (l Limits) pages() int {
	if l.MaxPages > 0 {
		return l.MaxPages
	}
	return DefaultMaxPages
}

func (l Limits) textBytes() int {
	if l.MaxTextBytes > 0 {
		return l.MaxTextBytes
	}
	return DefaultMaxTextBytes
}

// Text extracts pages from data. contentType is the stored type; when it is
// empty the type is sniffed from the bytes. The returned content type is the
// one actually used, so a caller can record what it read.
func Text(data []byte, contentType string, limits Limits) (*Result, error) {
	if len(data) == 0 {
		return nil, ErrEmpty
	}
	kind := normalise(contentType)
	if kind == "" {
		switch {
		case isPDF(data):
			kind = "application/pdf"
		case isDOCX(data):
			kind = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		case isText(data):
			kind = "text/plain"
		default:
			return nil, ErrUnsupported
		}
	}
	switch kind {
	case "application/pdf":
		return extractPDF(data, limits)
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return extractDOCX(data, limits)
	case "text/plain", "text/markdown":
		return extractText(data, kind, limits)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, kind)
	}
}

// normalise keeps the media type and drops parameters such as charset.
func normalise(contentType string) string {
	value := strings.ToLower(strings.TrimSpace(contentType))
	if i := strings.IndexByte(value, ';'); i >= 0 {
		value = strings.TrimSpace(value[:i])
	}
	return value
}

func isPDF(data []byte) bool {
	return len(data) >= 5 && string(data[:5]) == "%PDF-"
}

func isDOCX(data []byte) bool {
	return len(data) >= 4 && data[0] == 'P' && data[1] == 'K'
}

func isText(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for _, b := range data {
		if b == 0 {
			return false
		}
	}
	return true
}

func extractPDF(data []byte, limits Limits) (*Result, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	pages := 0
	if err != nil {
		if errors.Is(err, pdf.ErrInvalidPassword) {
			return nil, ErrEncrypted
		}
		infoPages, infoEncrypted, ok := pdfInfoInspect(data)
		if infoEncrypted {
			return nil, ErrEncrypted
		}
		if !ok || infoPages <= 0 {
			return nil, fmt.Errorf("extract: read PDF: %w", err)
		}
		reader = nil
		pages = infoPages
	} else {
		pages = reader.NumPage()
	}
	if pages <= 0 {
		return nil, ErrEmpty
	}
	maxPages := limits.pages()
	scanPages := pages
	truncated := false
	if pages > maxPages {
		// Explicit caller page bounds (such as hardening or unit tests) remain
		// strict errors; default production extractions truncate long textbooks
		// to their leading pages instead of failing.
		if limits.MaxPages > 0 {
			return nil, fmt.Errorf("%w: %d pages, limit %d", ErrTooManyPages, pages, maxPages)
		}
		scanPages = maxPages
		truncated = true
	}
	result := &Result{
		ContentType: "application/pdf",
		PageCount:   pages,
		Version:     Version,
		Pages:       make([]Page, 0, scanPages),
	}
	if popplerPages, err := extractPDFWithPoppler(data, scanPages, limits.textBytes()); err == nil && len(popplerPages) > 0 {
		result.Pages = popplerPages
	} else if errors.Is(err, ErrTooLarge) {
		return nil, err
	} else if reader != nil && !popplerInstalled() {
		var total int
		for page := 1; page <= scanPages; page++ {
			content := reader.Page(page).Content()
			text := normalisePDFLayout(piecesText(content.Text))
			if text == "" {
				continue
			}
			total += len(text)
			if total > limits.textBytes() {
				return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, limits.textBytes())
			}
			result.Pages = append(result.Pages, newPage(page, "", text))
		}
	}

	ocrApplied := false
	if !hasReadableExtractedPages(result.Pages, scanPages) {
		if ocrPages, attempted := extractPDFWithOCR(data, scanPages, limits.textBytes()); attempted && hasReadableExtractedPages(ocrPages, max(1, len(ocrPages))) {
			result.Pages = ocrPages
			ocrApplied = true
			if pages > len(ocrPages) {
				result.Warnings = append(result.Warnings,
					fmt.Sprintf("Scanned PDF detected. OCR read the first %d pages (cover and table of contents) of this %d-page document.", min(scanPages, defaultOCRMaxPages), pages))
			}
		} else {
			return nil, ErrNeedsOCR
		}
	}

	if truncated && !ocrApplied {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("Long PDF detected. Extracted the first %d pages of this %d-page document.", scanPages, pages))
	} else if !ocrApplied && len(result.Pages) < scanPages {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("%d of %d pages have no embedded text and are not citable", scanPages-len(result.Pages), scanPages))
	}
	return finish(result), nil
}

// extractPDFWithPoppler runs pdftotext -layout so multi-column PDFs, tables of
// contents and lecture outlines keep their line breaks and structure. It falls
// back cleanly (nil, nil) when pdftotext is unavailable in the environment.
func extractPDFWithPoppler(data []byte, maxPages int, maxBytes int) ([]Page, error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return nil, nil
	}
	tmp, err := os.CreateTemp("", "mathua-extract-*.pdf")
	if err != nil {
		return nil, nil
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, nil
	}
	if err := tmp.Close(); err != nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", "-f", "1", "-l", strconv.Itoa(maxPages), name, "-")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil
	}
	if err := cmd.Start(); err != nil {
		return nil, nil
	}
	// Cap raw output generously above maxBytes so layout padding on dense books
	// is normalized before checking the final extracted text budget.
	readCap := int64(maxBytes)*2 + (1 << 20)
	if readCap > 32<<20 {
		readCap = 32 << 20
	}
	raw, readErr := io.ReadAll(io.LimitReader(stdout, readCap+1))
	waitErr := cmd.Wait()
	if readErr != nil || waitErr != nil {
		return nil, nil
	}
	if int64(len(raw)) > readCap {
		return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, maxBytes)
	}
	rawPages := strings.Split(string(raw), "\f")
	out := make([]Page, 0, min(len(rawPages), maxPages))
	total := 0
	for i, chunk := range rawPages {
		if i >= maxPages {
			break
		}
		text := normalisePDFLayout(chunk)
		if text == "" {
			continue
		}
		total += len(text)
		if total > maxBytes {
			return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, maxBytes)
		}
		out = append(out, newPage(i+1, "", text))
	}
	return out, nil
}

// normalisePDFLayout preserves line boundaries and column spacing while
// trimming trailing whitespace and collapsing runs of empty lines. Keeping
// newlines intact lets downstream outline and schedule parsers read tables of
// contents and section headers accurately.
func normalisePDFLayout(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blankRun := 0
	for _, line := range lines {
		trimmedRight := strings.TrimRight(line, " \t")
		if strings.TrimSpace(trimmedRight) == "" {
			if len(out) == 0 || blankRun >= 1 {
				continue
			}
			blankRun++
			out = append(out, "")
			continue
		}
		blankRun = 0
		out = append(out, trimmedRight)
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n")
}

// piecesText joins the printed pieces of one page. A PDF writes text as
// positioned glyphs, so the piece boundary is not a word boundary: a space is
// inserted only where the gap between one piece's end and the next piece's
// start is wide enough to be a word space, and a new line always separates.
func piecesText(pieces []pdf.Text) string {
	var builder strings.Builder
	var previous pdf.Text
	have := false
	for _, piece := range pieces {
		if have {
			// A reader that reports no glyph width cannot tell a word gap from
			// a kern, and the stream already carries its own space glyphs, so a
			// space is added only when the previous piece had a measurable width
			// and the next piece starts beyond it.
			size := previous.FontSize
			if size <= 0 {
				size = 10
			}
			gap := piece.X - (previous.X + previous.W)
			if previous.W > 0 && gap > size*0.25 {
				builder.WriteByte(' ')
			}
			if math.Abs(piece.Y-previous.Y) >= size {
				builder.WriteByte('\n')
			}
		}
		builder.WriteString(piece.S)
		previous = piece
		have = true
	}
	return builder.String()
}

// extractDOCX reads paragraphs in document order and starts a new section at
// each heading. A DOCX has no fixed pagination, so Number stays 0 and a
// citation uses the heading and the ordinal.
func extractDOCX(data []byte, limits Limits) (*Result, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("extract: open DOCX: %w", err)
	}
	var document *zip.File
	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			document = file
			break
		}
	}
	if document == nil {
		return nil, errors.New("extract: the DOCX has no word/document.xml")
	}
	opened, err := document.Open()
	if err != nil {
		return nil, fmt.Errorf("extract: open DOCX body: %w", err)
	}
	defer opened.Close()
	paragraphs, err := readDOCXParagraphs(io.LimitReader(opened, maxDOCXPart))
	if err != nil {
		return nil, err
	}
	return sectionsFromParagraphs(paragraphs, limits)
}

type paragraph struct {
	text    string
	heading string
}

func readDOCXParagraphs(body io.Reader) ([]paragraph, error) {
	decoder := xml.NewDecoder(body)
	var (
		out      []paragraph
		current  paragraph
		inPara   bool
		inText   bool
		style    string
		textBuf  strings.Builder
		paraSeen bool
	)
	flush := func() {
		if !paraSeen {
			return
		}
		text := normaliseSpace(textBuf.String())
		if text != "" {
			current.text = text
			current.heading = headingFromStyle(style)
			out = append(out, current)
		}
		current = paragraph{}
		textBuf.Reset()
		style = ""
		paraSeen = false
	}
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("extract: read DOCX body: %w", err)
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch element.Name.Local {
			case "p":
				inPara, paraSeen = true, true
			case "pStyle":
				for _, attr := range element.Attr {
					if attr.Name.Local == "val" {
						style = attr.Value
					}
				}
			case "t":
				inText = true
			case "br":
				textBuf.WriteByte('\n')
			}
		case xml.CharData:
			if inPara && inText {
				textBuf.Write(element)
			}
		case xml.EndElement:
			switch element.Name.Local {
			case "t":
				inText = false
			case "p":
				flush()
				inPara = false
			}
		}
	}
	flush()
	return out, nil
}

// headingFromStyle recognises the built-in heading styles and rejects body
// styles that merely start with the same letters (Headingless, HeadingInfo).
func headingFromStyle(style string) string {
	lower := strings.ToLower(strings.TrimSpace(style))
	if lower == "title" || lower == "subtitle" {
		return lower
	}
	if !strings.HasPrefix(lower, "heading") {
		return ""
	}
	rest := lower[len("heading"):]
	rest = strings.TrimSpace(rest)
	if rest == "" || (len(rest) == 1 && rest[0] >= '1' && rest[0] <= '9') {
		return "heading"
	}
	return ""
}

func sectionsFromParagraphs(paragraphs []paragraph, limits Limits) (*Result, error) {
	result := &Result{
		ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		Version:     Version,
	}
	var (
		heading  string
		body     strings.Builder
		sections int
		total    int
	)
	flush := func() {
		text := normaliseSpace(body.String())
		body.Reset()
		if text == "" && heading == "" {
			return
		}
		if text == "" {
			// A heading with no body still names a citable location, but an
			// empty citation is not useful, so it waits for the next paragraph.
			return
		}
		sections++
		result.Pages = append(result.Pages, newPage(0, heading, text))
		total += len(text)
	}
	for _, para := range paragraphs {
		if para.heading != "" {
			flush()
			heading = para.text
			continue
		}
		body.WriteString(para.text)
		body.WriteByte('\n')
	}
	flush()
	if len(result.Pages) == 0 {
		return nil, ErrNeedsOCR
	}
	if total > limits.textBytes() {
		return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, limits.textBytes())
	}
	result.PageCount = sections
	return finish(result), nil
}

// textSafe reports whether bytes declared as text are actually text: no NUL
// bytes and no other control characters except tab, newline and carriage
// return. A UTF-8 decode failure is allowed because the source may use another
// encoding that still renders, but a control byte is never harmless.
func textSafe(data []byte) bool {
	for _, b := range data {
		switch {
		case b == '\t' || b == '\n' || b == '\r':
			continue
		case b < 0x20 || b == 0x7f:
			return false
		}
	}
	return true
}

// extractText reads a plain text or Markdown file. Markdown headings start a
// new section; plain text is one section, because inventing sections from
// blank lines would make a citation say more than the file does.
func extractText(data []byte, kind string, limits Limits) (*Result, error) {
	// A caller can declare text/plain for bytes that are not text. A NUL or
	// other control byte would be carried into a citation, a stored page and a
	// log line, so the declared type is checked against the bytes rather than
	// trusted.
	if !textSafe(data) {
		return nil, ErrUnsupported
	}
	// Markdown is split before whitespace is collapsed, because the line start
	// is the only thing that distinguishes a heading from the body.
	raw := string(data)
	if normaliseSpace(raw) == "" {
		return nil, ErrNeedsOCR
	}
	if len(raw) > limits.textBytes() {
		return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, limits.textBytes())
	}
	result := &Result{
		ContentType: kind,
		PageCount:   1,
		Version:     Version,
		Pages:       []Page{newPage(0, "", normaliseSpace(raw))},
	}
	if kind != "text/markdown" {
		return finish(result), nil
	}
	sections := markdownSections(raw)
	if len(sections) <= 1 {
		return finish(result), nil
	}
	result.Pages = sections
	result.PageCount = len(sections)
	return finish(result), nil
}

func markdownSections(text string) []Page {
	var (
		out     []Page
		heading string
		body    strings.Builder
	)
	flush := func() {
		content := normaliseSpace(body.String())
		body.Reset()
		if content == "" {
			return
		}
		out = append(out, newPage(0, heading, content))
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			if level <= 6 && level < len(trimmed) && trimmed[level] == ' ' {
				flush()
				heading = strings.TrimSpace(trimmed[level:])
				continue
			}
		}
		body.WriteString(trimmed)
		body.WriteByte('\n')
	}
	flush()
	if len(out) == 0 {
		return []Page{newPage(0, "", normaliseSpace(text))}
	}
	return out
}

// finish assigns the ordinal a citation uses when the source has no page
// numbers. Ordering is the extraction's own, so it is stable for these bytes.
func finish(result *Result) *Result {
	for i := range result.Pages {
		result.Pages[i].Ordinal = i + 1
	}
	return result
}

func newPage(number int, heading, text string) Page {
	sum := sha256.Sum256([]byte(text))
	return Page{
		Number:  number,
		Heading: heading,
		Text:    text,
		SHA256:  hex.EncodeToString(sum[:]),
	}
}

// normaliseSpace collapses every run of whitespace to one space and trims the
// result, so the same printed words give the same digest regardless of layout.
func normaliseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
