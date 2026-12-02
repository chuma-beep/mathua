package coursemapper

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

// The Course Mapper parser reads a file a learner uploads, and it is reachable
// from an import route. These tests are the second half of the Phase 7 parser
// evidence: a fuzz target and a corpus of hostile containers.

// FuzzExtract asserts that any bytes handed to the Course Mapper either produce
// a bounded document or an error, and never a panic.
func FuzzExtract(f *testing.F) {
	f.Add([]byte("%PDF-1.4\n"))
	f.Add([]byte("PK\x03\x04"))
	f.Add([]byte("plain text"))
	f.Add([]byte{0x00, 0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		document, contentType, err := Extract(data, 5)
		if err != nil {
			// A refusal can still carry the diagnostics gathered before it, so
			// only the bound is asserted here.
			if document != nil && len(document.Topics) > maxTopics {
				t.Fatalf("refused document carried %d topics", len(document.Topics))
			}
			return
		}
		if document == nil {
			t.Fatal("extract returned no document and no error")
		}
		if contentType == "" {
			t.Fatal("extract accepted a document with no content type")
		}
		if len(document.Topics) > maxTopics {
			t.Fatalf("topics = %d, limit = %d", len(document.Topics), maxTopics)
		}
	})
}

func TestHostileCourseDocumentsAreRefusedOrBounded(t *testing.T) {
	withoutBody := zipBytes(t, nil)
	longBody := strings.Repeat("<w:p><w:r><w:t>x</w:t></w:r></w:p>", 500)
	nested := strings.Repeat("<a>", 5000) + "text" + strings.Repeat("</a>", 5000)
	manyHeadings := &strings.Builder{}
	manyHeadings.WriteString(`<w:document xmlns:w="x"><w:body>`)
	for i := 0; i < maxTopics+40; i++ {
		manyHeadings.WriteString(`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Week `)
		manyHeadings.WriteString(strings.Repeat("1", 1))
		manyHeadings.WriteString(`</w:t></w:r></w:p>`)
	}
	manyHeadings.WriteString(`</w:body></w:document>`)

	cases := []struct {
		name string
		data []byte
	}{
		{name: "empty", data: nil},
		{name: "truncated pdf", data: []byte("%PDF-1.4\n1 0 obj\n<< /Type /Page ")},
		{name: "not a course document", data: []byte("just some words")},
		{name: "docx without a body part", data: withoutBody},
		{name: "docx with an entity", data: docxBytes(t, `<w:document xmlns:w="x"><w:body><w:p><w:r><w:t>&amp;amp;amp;</w:t></w:r></w:p></w:body></w:document>`)},
		{name: "docx with nested markup", data: docxBytes(t, `<w:document xmlns:w="x"><w:body>`+nested+`</w:body></w:document>`)},
		{name: "docx with five hundred runs", data: docxBytes(t, `<w:document xmlns:w="x"><w:body>`+longBody+`</w:body></w:document>`)},
		{name: "docx with more headings than topics", data: docxBytes(t, manyHeadings.String())},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			document, _, _ := Extract(tc.data, 200)
			if document != nil && len(document.Topics) > maxTopics {
				t.Fatalf("topics = %d, limit = %d", len(document.Topics), maxTopics)
			}
		})
	}
}

// zipBytes builds a DOCX container with an optional body. A nil body omits
// word/document.xml, which is the malformed shape a parser must refuse.
func zipBytes(t *testing.T, body []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	if body != nil {
		entry, err := writer.Create("word/document.xml")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	other, err := writer.Create("docProps/core.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Write([]byte("<core/>")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
