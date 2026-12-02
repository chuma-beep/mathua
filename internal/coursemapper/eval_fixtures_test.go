package coursemapper

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// The evaluation corpus is committed as structured text, not as binary
// documents. Building the fixtures in the test keeps the repository free of
// opaque blobs and makes every byte that the extractor sees reviewable.

type evalPDFLine struct {
	Text string
	Size float64
	X    float64
	Y    float64
}

type evalPDFPage struct {
	lines []evalPDFLine
	y     float64
}

func newEvalPDFPage() *evalPDFPage {
	return &evalPDFPage{y: 750}
}

func (p *evalPDFPage) text(s string, size float64) *evalPDFPage {
	p.lines = append(p.lines, evalPDFLine{Text: s, Size: size, X: 72, Y: p.y})
	p.y -= size + 6
	return p
}

func (p *evalPDFPage) heading(s string, size float64) *evalPDFPage {
	p.y -= 6
	return p.text(s, size)
}

func (p *evalPDFPage) row(cells []string, xs []float64, size float64) *evalPDFPage {
	for i, cell := range cells {
		x := 72.0
		if i < len(xs) {
			x = xs[i]
		}
		p.lines = append(p.lines, evalPDFLine{Text: cell, Size: size, X: x, Y: p.y})
	}
	p.y -= size + 6
	return p
}

func (p *evalPDFPage) column(x float64, s string, size float64) *evalPDFPage {
	p.lines = append(p.lines, evalPDFLine{Text: s, Size: size, X: x, Y: p.y})
	p.y -= size + 6
	return p
}

func (p *evalPDFPage) gap(h float64) *evalPDFPage {
	p.y -= h
	return p
}

func buildEvalPDF(t *testing.T, pages []*evalPDFPage) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	nPages := len(pages)
	objCount := 3 + 2*nPages
	offsets := make([]int, objCount+1)
	writeObj := func(n int, body string) {
		offsets[n] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", n, body)
	}
	kids := make([]string, nPages)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), nPages))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for i, page := range pages {
		pageObj := 4 + 2*i
		contentObj := 5 + 2*i
		writeObj(pageObj, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", contentObj))
		var stream strings.Builder
		for _, line := range page.lines {
			size := line.Size
			if size <= 0 {
				size = 11
			}
			fmt.Fprintf(&stream, "BT /F1 %.1f Tf %.1f %.1f Td (%s) Tj ET\n", size, line.X, line.Y, escapePDFString(line.Text))
		}
		writeObj(contentObj, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", stream.Len(), stream.String()))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", objCount+1)
	for i := 1; i <= objCount; i++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", objCount+1, xref)
	return b.Bytes()
}

func escapePDFString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	return r.Replace(s)
}

type evalDOCXElem struct {
	Kind  string // heading | para | bullet | table | pagebreak
	Text  string
	Level int
	Cells []string
}

func buildEvalDOCX(t *testing.T, elems []evalDOCXElem) []byte {
	t.Helper()
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	body.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	esc := func(s string) string {
		r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
		return r.Replace(s)
	}
	for _, e := range elems {
		switch e.Kind {
		case "heading":
			level := e.Level
			if level < 1 {
				level = 1
			}
			fmt.Fprintf(&body, `<w:p><w:pPr><w:pStyle w:val="Heading%d"/></w:pPr><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, level, esc(e.Text))
		case "para":
			fmt.Fprintf(&body, `<w:p><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, esc(e.Text))
		case "bullet":
			fmt.Fprintf(&body, `<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, esc(e.Text))
		case "table":
			body.WriteString(`<w:tbl>`)
			for _, row := range e.Cells {
				body.WriteString(`<w:tr>`)
				for _, cell := range strings.Split(row, "|") {
					fmt.Fprintf(&body, `<w:tc><w:p><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p></w:tc>`, esc(cell))
				}
				body.WriteString(`</w:tr>`)
			}
			body.WriteString(`</w:tbl>`)
		case "pagebreak":
			body.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)
		}
	}
	body.WriteString(`</w:body></w:document>`)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	add("[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"></Types>`)
	add("word/document.xml", body.String())
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}
