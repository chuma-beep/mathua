package coursemapper

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
)

func TestBuildStructuralDigestIncludesMultiPageTextbookTOC(t *testing.T) {
	pages := []PageText{
		{Page: 1, Text: "Cover Page"},
		{Page: 2, Text: "Advanced Engineering Mathematics\nK. A. Stroud"},
		{Page: 3, Text: "Copyright Notice"},
	}
	subjects := []string{
		"Polynomial Equations", "Laplace Transforms", "Z Transforms", "Fourier Series",
		"Complex Fourier Series", "Power Series Solutions", "Partial Differentiation",
		"Matrix Algebra", "Eigenvalues and Eigenvectors", "Line Integrals",
		"Vector Analysis", "Complex Integration",
	}
	for p := 4; p <= 14; p++ {
		var lines []string
		if p == 4 {
			lines = append(lines, "Contents")
		} else {
			lines = append(lines, fmt.Sprintf("Contents %d", p))
		}
		subj := subjects[(p-4)%len(subjects)]
		for k := 1; k <= 10; k++ {
			lines = append(lines, fmt.Sprintf("%s section %d overview %d", subj, k, p*40+k))
		}
		pages = append(pages, PageText{Page: p, Text: strings.Join(lines, "\n")})
	}
	for p := 15; p <= 20; p++ {
		pages = append(pages, PageText{Page: p, Text: "Preface narrative text without page numbers."})
	}

	digest := BuildStructuralDigest(pages, DigestMaxChars)
	if len(digest) > DigestMaxChars {
		t.Fatalf("digest exceeded max chars: %d > %d", len(digest), DigestMaxChars)
	}
	gotPages := digestPageOrder(digest)
	seen := map[int]bool{}
	for _, p := range gotPages {
		seen[p] = true
	}
	for p := 4; p <= 14; p++ {
		if !seen[p] {
			t.Fatalf("expected TOC page %d in structural digest, got pages %v", p, gotPages)
		}
	}
}

func TestExtractLongPDFTruncatesInsteadOfFailing(t *testing.T) {
	var pages []*evalPDFPage
	for i := 0; i < 6; i++ {
		p := newEvalPDFPage()
		if i == 0 {
			p.heading("MATH 301 Engineering Mathematics", 16)
			p.text("1. Laplace transforms", 11)
			p.text("2. Fourier series", 11)
			p.text("3. Eigenvalues and eigenvectors", 11)
		} else {
			p.text(fmt.Sprintf("Worked examples page %d", i+1), 11)
		}
		pages = append(pages, p)
	}
	data := buildEvalPDF(t, pages)

	doc, ct, err := Extract(data, 3)
	if err != nil {
		t.Fatalf("long PDF should truncate instead of erroring, got: %v", err)
	}
	if ct != "application/pdf" {
		t.Fatalf("content type = %q, want application/pdf", ct)
	}
	if doc.PageCount != 6 {
		t.Fatalf("PageCount = %d, want 6", doc.PageCount)
	}
	joinedDiag := strings.Join(doc.Diagnostics, " ")
	if !strings.Contains(joinedDiag, "pages_scanned=3/6") {
		t.Fatalf("expected pages_scanned=3/6 diagnostic, got %v", doc.Diagnostics)
	}
}

func TestHasReadableTextRejectsMultiPageWatermarkOnly(t *testing.T) {
	if hasReadableText("ephraim", 200) {
		t.Fatal("single watermark word across 200 pages must not be treated as readable text")
	}
	if hasReadableText("Scanned by CamScanner", 12) {
		t.Fatal("scanner footer alone across 12 pages must not be treated as readable text")
	}
	if !hasReadableText("Linear algebra", 1) {
		t.Fatal("short 1-page title must remain readable")
	}
}

func TestExtractRealScannedTextbookFromEnv(t *testing.T) {
	pdfPath := strings.TrimSpace(os.Getenv("MATHUA_TEST_SCANNED_PDF"))
	if pdfPath == "" {
		t.Skip("set MATHUA_TEST_SCANNED_PDF to run live scanned textbook extraction test")
	}
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		t.Fatalf("read scanned pdf: %v", err)
	}
	start := time.Now()
	doc, ct, err := Extract(data, 200)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Extract(%s) failed after %v: %v", pdfPath, elapsed, err)
	}
	if ct != "application/pdf" {
		t.Fatalf("content type = %q, want application/pdf", ct)
	}
	if doc.NeedsOCR || doc.EmptyReason == EmptyReasonNoText {
		t.Fatalf("expected OCR to recover text from %s, got empty/needs_ocr: %+v", pdfPath, doc.Diagnostics)
	}
	if len(doc.Digest) < 2000 {
		t.Fatalf("expected rich TOC digest, got %d chars", len(doc.Digest))
	}

	dag, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatalf("load concept DAG: %v", err)
	}
	mapper := NewMapper(dag)
	mapped := mapper.MapDocument(doc)
	matched := 0
	for _, tp := range mapped {
		if tp.ConceptID != "" {
			matched++
		}
	}
	t.Logf("extracted %s in %v: pages=%d digest=%d chars raw_topics=%d mapped_topics=%d matched=%d origin=%s title=%q",
		pdfPath, elapsed.Round(time.Millisecond), doc.PageCount, len(doc.Digest), len(doc.Topics), len(mapped), matched, doc.Origin, doc.Meta.Title)
	t.Logf("diagnostics=%v warnings=%v", doc.Diagnostics, doc.Warnings)
	for i := 0; i < len(mapped) && i < 20; i++ {
		t.Logf("  topic[%d]: %q -> %s (%s)", i+1, mapped[i].Name, mapped[i].ConceptLabel, mapped[i].Confidence)
	}
	if matched < 10 {
		t.Fatalf("expected at least 10 matched math concepts from Stroud TOC, got %d (total=%d)", matched, len(mapped))
	}
}
