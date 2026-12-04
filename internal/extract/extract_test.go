package extract

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// buildPDF writes a minimal valid PDF with one Helvetica text line per page.
// The fixture is generated rather than checked in so the expected text is
// visible in the test that asserts it.
func buildPDF(t testing.TB, pages []string) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	var offsets []int
	object := func(number int, body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", number, body)
	}
	kids := make([]string, 0, len(pages))
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", 4+2*i))
	}
	object(1, "<< /Type /Catalog /Pages 2 0 R >>")
	object(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))
	object(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for i, text := range pages {
		stream := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", escapePDF(text))
		object(4+2*i, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>",
			5+2*i))
		object(5+2*i, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(offsets)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return buf.Bytes()
}

func escapePDF(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	return replacer.Replace(s)
}

type docxPara struct {
	style string
	text  string
}

func buildDOCX(t testing.TB, paragraphs []docxPara) []byte {
	t.Helper()
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	body.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, para := range paragraphs {
		body.WriteString("<w:p>")
		if para.style != "" {
			body.WriteString(`<w:pPr><w:pStyle w:val="` + para.style + `"/></w:pPr>`)
		}
		body.WriteString(`<w:r><w:t>` + xmlEscape(para.text) + `</w:t></w:r></w:p>`)
	}
	body.WriteString(`</w:body></w:document>`)

	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	file, err := writer.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte(body.String())); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func xmlEscape(s string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return replacer.Replace(s)
}

func TestPDFPagesAreCitable(t *testing.T) {
	data := buildPDF(t, []string{"Course overview", "Week one: limits"})
	result, err := Text(data, "application/pdf", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != Version || result.ContentType != "application/pdf" {
		t.Fatalf("result header: %+v", result)
	}
	if result.PageCount != 2 || len(result.Pages) != 2 {
		t.Fatalf("pages: count %d, got %d", result.PageCount, len(result.Pages))
	}
	for i, page := range result.Pages {
		if page.Number != i+1 || page.Ordinal != i+1 {
			t.Fatalf("page %d numbering: %+v", i, page)
		}
		if len(page.SHA256) != 64 {
			t.Fatalf("page %d digest: %q", i, page.SHA256)
		}
	}
	if !strings.Contains(result.Pages[0].Text, "Course overview") {
		t.Fatalf("page 1 text: %q", result.Pages[0].Text)
	}
	if !strings.Contains(result.Pages[1].Text, "Week one") {
		t.Fatalf("page 2 text: %q", result.Pages[1].Text)
	}
}

func TestPDFWithoutTextNeedsOCR(t *testing.T) {
	data := buildPDF(t, []string{""})
	if _, err := Text(data, "application/pdf", Limits{}); !errors.Is(err, ErrNeedsOCR) {
		t.Fatalf("blank PDF: got %v want ErrNeedsOCR", err)
	}
}

func TestPDFPageLimitIsEnforced(t *testing.T) {
	data := buildPDF(t, []string{"one", "two", "three"})
	if _, err := Text(data, "application/pdf", Limits{MaxPages: 2}); !errors.Is(err, ErrTooManyPages) {
		t.Fatalf("page limit: got %v want ErrTooManyPages", err)
	}
}

func TestDOCXSectionsUseHeadings(t *testing.T) {
	data := buildDOCX(t, []docxPara{
		{style: "Title", text: "Syllabus"},
		{text: "This course covers algebra."},
		{style: "Heading1", text: "Week 1"},
		{text: "Limits and continuity."},
		{style: "Heading2", text: "Week 2"},
		{text: "Derivatives."},
	})
	result, err := Text(data, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Pages) != 3 {
		t.Fatalf("sections: got %d, want 3: %+v", len(result.Pages), result.Pages)
	}
	if result.Pages[0].Heading != "Syllabus" || !strings.Contains(result.Pages[0].Text, "algebra") {
		t.Fatalf("section 1: %+v", result.Pages[0])
	}
	if result.Pages[1].Heading != "Week 1" || !strings.Contains(result.Pages[1].Text, "Limits") {
		t.Fatalf("section 2: %+v", result.Pages[1])
	}
	if result.Pages[2].Heading != "Week 2" || !strings.Contains(result.Pages[2].Text, "Derivatives") {
		t.Fatalf("section 3: %+v", result.Pages[2])
	}
	for i, page := range result.Pages {
		if page.Number != 0 || page.Ordinal != i+1 {
			t.Fatalf("section %d numbering: %+v", i, page)
		}
	}
}

func TestDOCXTitleIsNotMistakenForAHeadingStyle(t *testing.T) {
	data := buildDOCX(t, []docxPara{
		{style: "HeadingInfo", text: "Not a heading"},
		{text: "Body text."},
	})
	result, err := Text(data, "", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Pages) != 1 || result.Pages[0].Heading != "" {
		t.Fatalf("unexpected sections: %+v", result.Pages)
	}
	if result.ContentType != "application/vnd.openxmlformats-officedocument.wordprocessingml.document" {
		t.Fatalf("sniffed type: %q", result.ContentType)
	}
}

func TestMarkdownHeadingsStartSections(t *testing.T) {
	source := []byte("# Course\n\nIntro text.\n\n## Week 1\nLimits.\n\n## Week 2\nDerivatives.\n")
	result, err := Text(source, "text/markdown", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Pages) != 3 {
		t.Fatalf("sections: got %d, want 3: %+v", len(result.Pages), result.Pages)
	}
	if result.Pages[1].Heading != "Week 1" || result.Pages[2].Heading != "Week 2" {
		t.Fatalf("headings: %+v", result.Pages)
	}
	if result.Pages[0].Number != 0 {
		t.Fatalf("markdown has no pages: %+v", result.Pages[0])
	}
}

func TestPlainTextIsOneSection(t *testing.T) {
	result, err := Text([]byte("One line.\n\nAnother line."), "text/plain; charset=utf-8", Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Pages) != 1 || result.PageCount != 1 {
		t.Fatalf("plain text split into %d sections", len(result.Pages))
	}
	if result.Pages[0].Text != "One line. Another line." {
		t.Fatalf("text: %q", result.Pages[0].Text)
	}
	if result.ContentType != "text/plain" {
		t.Fatalf("content type: %q", result.ContentType)
	}
}

func TestTextLimitIsEnforced(t *testing.T) {
	if _, err := Text([]byte(strings.Repeat("a", 200)), "text/plain", Limits{MaxTextBytes: 100}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("text limit: got %v want ErrTooLarge", err)
	}
}

func TestEmptyAndUnsupportedInputs(t *testing.T) {
	if _, err := Text(nil, "application/pdf", Limits{}); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty: got %v want ErrEmpty", err)
	}
	if _, err := Text([]byte{0x00, 0x01, 0x02}, "application/zip", Limits{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("unsupported: got %v want ErrUnsupported", err)
	}
	if _, err := Text([]byte("%PDF-1.4\nnot really a pdf"), "application/pdf", Limits{}); err == nil {
		t.Fatal("malformed PDF was accepted")
	}
}

func TestPDFPreservesLineBreaksForOutlines(t *testing.T) {
	// Build a valid 1-page PDF containing multiple positioned text lines so
	// tables of contents and syllabus headings keep line boundaries intact.
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	var offsets []int
	object := func(number int, body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", number, body)
	}
	object(1, "<< /Type /Catalog /Pages 2 0 R >>")
	object(2, "<< /Type /Pages /Kids [4 0 R] /Count 1 >>")
	object(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	stream := strings.Join([]string{
		"BT /F1 12 Tf 72 720 Td (TABLE OF CONTENTS) Tj ET",
		"BT /F1 12 Tf 72 690 Td (UNIT 1 Vector Algebra) Tj ET",
		"BT /F1 12 Tf 72 660 Td (UNIT 2 Dot Product and Projections) Tj ET",
		"BT /F1 12 Tf 72 630 Td (UNIT 3 Definite Integrals) Tj ET",
	}, "\n")
	object(4, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents 5 0 R >>")
	object(5, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(offsets)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)

	result, err := Text(buf.Bytes(), "application/pdf", Limits{})
	if err != nil {
		t.Fatalf("extract multi-line PDF: %v", err)
	}
	if len(result.Pages) != 1 {
		t.Fatalf("got %d pages, want 1", len(result.Pages))
	}
	lines := strings.Split(result.Pages[0].Text, "\n")
	if len(lines) < 4 {
		t.Fatalf("expected >= 4 preserved lines, got %d: %q", len(lines), result.Pages[0].Text)
	}
}
