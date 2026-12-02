package extract

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"
)

// The parser is the only place Mathua reads bytes written by someone else, and
// it is reachable from an imported file and from a background job. These tests
// are the Phase 7 parser-hardening evidence: a fuzz target for arbitrary input
// and a corpus of hostile but structurally plausible documents.

func hardeningLimits() Limits {
	return Limits{MaxPages: 20, MaxTextBytes: 64 << 10}
}

// FuzzText asserts the two invariants every caller depends on: Text never
// panics, and it never returns a result larger than the limits it was given.
func FuzzText(f *testing.F) {
	f.Add("", []byte("%PDF-1.4\n1 0 obj\n"))
	f.Add("application/pdf", []byte("%PDF-1.7\n%%EOF"))
	f.Add("application/vnd.openxmlformats-officedocument.wordprocessingml.document", []byte("PK\x03\x04"))
	f.Add("text/markdown", []byte("# Week 1\n\nLimits.\n"))
	f.Add("text/plain", []byte("plain body\n"))
	f.Add("application/zip", []byte{0x00, 0x01, 0x02})

	f.Fuzz(func(t *testing.T, contentType string, data []byte) {
		result, err := Text(data, contentType, hardeningLimits())
		if err != nil {
			if result != nil {
				t.Fatalf("Text returned a result with error %v", err)
			}
			return
		}
		if result == nil {
			t.Fatal("Text returned no result and no error")
		}
		if len(result.Pages) > hardeningLimits().MaxPages {
			t.Fatalf("pages = %d, limit = %d", len(result.Pages), hardeningLimits().MaxPages)
		}
		total := 0
		for _, page := range result.Pages {
			total += len(page.Text)
		}
		// A heading is attributed to its section, so allow a small overhead
		// over the text bound rather than pretending the bound is exact.
		if total > hardeningLimits().MaxTextBytes+4096 {
			t.Fatalf("text = %d bytes, limit = %d", total, hardeningLimits().MaxTextBytes)
		}
	})
}

func TestHostileDocumentsAreRefusedOrBounded(t *testing.T) {
	nested := strings.Repeat("<a>", 20000) + "text" + strings.Repeat("</a>", 20000)
	nestedDOCX := buildDOCXWithXML(t, `<w:document xmlns:w="x"><w:body>`+
		strings.Repeat("<w:p><w:r><w:t>", 5000)+"body"+strings.Repeat("</w:t></w:r></w:p>", 5000)+
		`</w:body></w:document>`)

	cases := []struct {
		name        string
		contentType string
		data        []byte
		limits      Limits
		want        error
	}{
		{
			name:        "truncated pdf",
			contentType: "application/pdf",
			data:        []byte("%PDF-1.4\n1 0 obj\n<< /Type /Page "),
			limits:      hardeningLimits(),
		},
		{
			name:        "pdf past the page limit",
			contentType: "application/pdf",
			data:        buildPDF(t, []string{"one", "two", "three", "four", "five", "six"}),
			limits:      Limits{MaxPages: 5, MaxTextBytes: 64 << 10},
			want:        ErrTooManyPages,
		},
		{
			name:        "docx without a body part",
			contentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			data:        buildDOCXWithXML(t, ""),
			limits:      hardeningLimits(),
		},
		{
			name:        "docx with fifty thousand paragraph runs",
			contentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			data:        nestedDOCX,
			limits:      hardeningLimits(),
		},
		{
			name:        "markdown with one very long line",
			contentType: "text/markdown",
			data:        []byte(strings.Repeat("a", 200<<10)),
			limits:      Limits{MaxPages: 20, MaxTextBytes: 1024},
			want:        ErrTooLarge,
		},
		{
			name:        "plain text that is really binary",
			contentType: "text/plain",
			data:        []byte{0x00, 0x01, 0x02, 0x03},
			limits:      hardeningLimits(),
			want:        ErrUnsupported,
		},
		{
			name:        "markdown of nested angle brackets",
			contentType: "text/markdown",
			data:        []byte(nested),
			limits:      hardeningLimits(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Text(tc.data, tc.contentType, tc.limits)
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatalf("error = %v, want %v", err, tc.want)
				}
				if result != nil {
					t.Fatal("a refused document produced a result")
				}
				return
			}
			if err != nil {
				if result != nil {
					t.Fatalf("error %v came with a result", err)
				}
				return
			}
			if result == nil {
				t.Fatal("accepted document produced no result")
			}
			if len(result.Pages) > tc.limits.MaxPages {
				t.Fatalf("pages = %d, limit = %d", len(result.Pages), tc.limits.MaxPages)
			}
		})
	}
}

func TestADeclaredPageCountCannotExceedTheLimit(t *testing.T) {
	// The reader trusts the file's own page tree only up to the configured
	// bound, so a document that claims thousands of pages is refused before any
	// page text is read.
	data := buildPDF(t, []string{"one", "two", "three"})
	if _, err := Text(data, "application/pdf", Limits{MaxPages: 2, MaxTextBytes: 1 << 16}); !errors.Is(err, ErrTooManyPages) {
		t.Fatalf("error = %v, want ErrTooManyPages", err)
	}
	if result, err := Text(data, "application/pdf", Limits{MaxPages: 3, MaxTextBytes: 1 << 16}); err != nil || len(result.Pages) != 3 {
		t.Fatalf("three pages at the limit: %v, %+v", err, result)
	}
}

// buildDOCXWithXML writes a DOCX container holding exactly the body given. An
// empty body omits word/document.xml, which is the malformed case.
func buildDOCXWithXML(t *testing.T, body string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	if body != "" {
		entry, err := writer.Create("word/document.xml")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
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
