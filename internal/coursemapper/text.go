package coursemapper

import (
	"archive/zip"
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxTextPages        = 200
	maxTextPageChars    = 2000
	maxSegmentTextChars = 20000
)

var (
	markdownHeadingRE = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	blankRunRE        = regexp.MustCompile(`\n[ \t]*\n+`)
)

// detectUnsupportedFormat names common formats that Course Mapper v3 refuses
// by magic bytes so the learner sees why a file was rejected instead of a
// generic format error.
func detectUnsupportedFormat(data []byte) string {
	trimmed := bytes.TrimSpace(data)
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "JPEG image (upload a text PDF, DOCX, Markdown or plain text file)"
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "PNG image (upload a text PDF, DOCX, Markdown or plain text file)"
	case bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")):
		return "GIF image (upload a text PDF, DOCX, Markdown or plain text file)"
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "WebP image (upload a text PDF, DOCX, Markdown or plain text file)"
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		if zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
			for _, f := range zr.File {
				name := strings.ToLower(f.Name)
				switch {
				case name == "xl/workbook.xml":
					return "Excel spreadsheet (spreadsheets are not supported; export as PDF, DOCX or plain text)"
				case name == "ppt/presentation.xml":
					return "PowerPoint slides (slides are not supported; export as PDF, DOCX or plain text)"
				case name == "mimetype":
					return "EPUB or OpenDocument archive (upload a PDF, DOCX, Markdown or plain text file)"
				}
			}
		}
		return "ZIP archive (upload a PDF, DOCX, Markdown or plain text file)"
	case bytes.HasPrefix(trimmed, []byte("{\\rtf")):
		return "RTF document (save as DOCX, PDF or plain text)"
	default:
		return "binary or unsupported file"
	}
}

// isPlainText reports whether data is valid UTF-8 free of disallowed ASCII
// control bytes. Whitespace controls (\t, \n, \r, \f) are allowed; NUL and
// binary control codes are rejected so arbitrary files never sneak in as text.
func isPlainText(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	// Strip UTF-8 BOM when checking.
	body := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(body) {
		return false
	}
	for _, b := range body {
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' && b != '\f' {
			return false
		}
		if b == 0x7F {
			return false
		}
	}
	return true
}

func looksLikeMarkdown(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if markdownHeadingRE.MatchString(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

// extractText parses plain text or Markdown into virtual pages, sections,
// segments and Direction A topics. Whitespace-only input returns an empty
// document with empty_reason=no_text and nil error.
func extractText(data []byte, maxPages int) (*ExtractedDocument, string, error) {
	body := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	raw := strings.ReplaceAll(string(body), "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	contentType := "text/plain"
	formatTag := "text"
	if looksLikeMarkdown(raw) {
		contentType = "text/markdown"
		formatTag = "markdown"
	}

	if strings.TrimSpace(raw) == "" {
		doc := &ExtractedDocument{
			PageCount:   0,
			Origin:      OriginEmpty,
			EmptyReason: EmptyReasonNoText,
			Diagnostics: []string{
				"format=" + formatTag,
				"pages=0",
				"text=0",
				"empty_reason=no_text",
			},
			Warnings: []string{"the file contains no readable text"},
		}
		return doc, contentType, nil
	}

	if maxPages <= 0 || maxPages > maxTextPages {
		maxPages = maxTextPages
	}

	pages, sections := splitTextToPages(raw, maxPages)
	doc := &ExtractedDocument{
		PageCount: len(pages),
		Sections:  sections,
		Diagnostics: []string{
			fmt.Sprintf("format=%s pages=%d", formatTag, len(pages)),
		},
	}

	// Build blocks for metadata extraction (course code, title, objectives, exam date).
	blocks := textBlocksFromPages(pages)
	metaDoc := analyseBlocks(blocks, len(pages), formatTag)
	doc.Meta = metaDoc.Meta
	if doc.Meta.Title.Value == "" {
		for _, sec := range sections {
			if sec.Heading != "" {
				doc.Meta.Title = Field{Value: sec.Heading, Status: StatusExplicit, Source: fmt.Sprintf("p.%d", sec.Page)}
				break
			}
		}
	}

	// Segment the document (Markdown headings first, then outline/headings/whole doc).
	segments, segSource := segmentTextDocument(pages, sections)
	doc.Segments = segments
	doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("segments=%d segments_source=%s", len(segments), segSource))

	// Run Direction A (outline, schedule, nested/heading blocks) across segments.
	topics, origin := extractDirectionA(pages, segments, nil)
	doc.Topics = topics
	doc.Origin = origin
	if origin != "" {
		doc.Diagnostics = append(doc.Diagnostics, fmt.Sprintf("topics_source=%s topics=%d", origin, len(topics)))
	} else {
		doc.Diagnostics = append(doc.Diagnostics, "topics_source=none topics=0")
	}
	doc.Digest = BuildStructuralDigest(pages, DigestMaxChars)
	return doc, contentType, nil
}

// splitTextToPages breaks UTF-8 text on blank-line runs into virtual pages,
// capping at maxPages pages and maxTextPageChars characters per page.
// Markdown headings become Section records with their heading level.
func splitTextToPages(raw string, maxPages int) ([]PageText, []Section) {
	chunks := blankRunRE.Split(strings.TrimSpace(raw), -1)
	pages := make([]PageText, 0, minInt(len(chunks), maxPages))
	var sections []Section

	var current strings.Builder
	flush := func() {
		text := strings.TrimSpace(current.String())
		if text == "" || len(pages) >= maxPages {
			current.Reset()
			return
		}
		pages = append(pages, PageText{Page: len(pages) + 1, Text: text})
		current.Reset()
	}

	for _, chunk := range chunks {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		if len(pages) >= maxPages {
			break
		}
		// Split oversized single paragraphs into <= maxTextPageChars rune slices.
		parts := splitByMaxRunes(chunk, maxTextPageChars)
		for _, part := range parts {
			if len(pages) >= maxPages {
				break
			}
			// A Markdown heading starts a new page when the current buffer is
			// non-empty and nearing half capacity, keeping headings with their body.
			isHeading := markdownHeadingRE.MatchString(firstLine(part))
			if current.Len() > 0 && (len([]rune(current.String()))+len([]rune(part))+2 > maxTextPageChars || (isHeading && current.Len() > maxTextPageChars/2)) {
				flush()
				if len(pages) >= maxPages {
					break
				}
			}
			if current.Len() > 0 {
				current.WriteString("\n\n")
			}
			current.WriteString(part)
		}
	}
	flush()

	// Collect Markdown heading sections with their page numbers and body text.
	var curSec *Section
	var curBody strings.Builder
	commitSec := func(endPage int) {
		if curSec == nil {
			return
		}
		text, truncated := truncateSegmentText(strings.TrimSpace(curBody.String()))
		curSec.EndPage = endPage
		curSec.Text = text
		curSec.Truncated = truncated
		sections = append(sections, *curSec)
		curSec = nil
		curBody.Reset()
	}

	for _, p := range pages {
		for _, line := range strings.Split(p.Text, "\n") {
			trimmed := strings.TrimSpace(line)
			if m := markdownHeadingRE.FindStringSubmatch(trimmed); m != nil {
				commitSec(p.Page)
				level := len(m[1])
				if level > 3 {
					level = 3
				}
				curSec = &Section{
					Heading: strings.TrimSpace(m[2]),
					Level:   level,
					Page:    p.Page,
					EndPage: p.Page,
				}
				continue
			}
			if curSec != nil && trimmed != "" {
				if curBody.Len() > 0 {
					curBody.WriteByte('\n')
				}
				curBody.WriteString(trimmed)
			}
		}
	}
	if len(pages) > 0 {
		commitSec(pages[len(pages)-1].Page)
	}
	return pages, sections
}

func splitByMaxRunes(s string, limit int) []string {
	r := []rune(s)
	if len(r) <= limit {
		return []string{s}
	}
	var out []string
	for len(r) > 0 {
		n := limit
		if len(r) <= n {
			out = append(out, string(r))
			break
		}
		cut := n
		for cut > n/2 && r[cut-1] != '\n' && r[cut-1] != ' ' {
			cut--
		}
		if cut <= n/2 {
			cut = n
		}
		out = append(out, strings.TrimSpace(string(r[:cut])))
		r = []rune(strings.TrimSpace(string(r[cut:])))
	}
	return out
}

func textBlocksFromPages(pages []PageText) []block {
	var blocks []block
	for _, p := range pages {
		for _, raw := range strings.Split(p.Text, "\n") {
			t := strings.TrimSpace(raw)
			if t == "" {
				continue
			}
			if m := markdownHeadingRE.FindStringSubmatch(t); m != nil {
				blocks = append(blocks, block{
					kind:   blockHeading,
					text:   strings.TrimSpace(m[2]),
					level:  len(m[1]),
					page:   p.Page,
					source: fmt.Sprintf("p.%d", p.Page),
				})
				continue
			}
			blocks = append(blocks, block{
				kind:   blockParagraph,
				text:   t,
				page:   p.Page,
				source: fmt.Sprintf("p.%d", p.Page),
			})
		}
	}
	return blocks
}

func truncateSegmentText(text string) (string, bool) {
	if len(text) <= maxSegmentTextChars {
		return text, false
	}
	cut := maxSegmentTextChars
	for cut > maxSegmentTextChars-200 && cut > 0 && text[cut-1] != '\n' && text[cut-1] != ' ' {
		cut--
	}
	return strings.TrimSpace(text[:cut]), true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
