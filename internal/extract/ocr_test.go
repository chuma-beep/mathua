package extract

import "testing"

func TestHasReadableExtractedPagesRejectsMultiPageWatermark(t *testing.T) {
	if hasReadableExtractedPages([]Page{{Number: 1, Text: "ephraim"}}, 200) {
		t.Fatal("single watermark word across 200 pages must not count as readable text")
	}
	if hasReadableExtractedPages([]Page{{Number: 1, Text: "Scanned by CamScanner"}}, 10) {
		t.Fatal("scanner footer alone across 10 pages must not count as readable text")
	}
	if !hasReadableExtractedPages([]Page{{Number: 1, Text: "Linear algebra and matrices"}}, 1) {
		t.Fatal("single-page readable text must pass")
	}
}
