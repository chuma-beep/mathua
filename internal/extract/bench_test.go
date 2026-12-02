package extract

import (
	"strings"
	"testing"
)

// These benchmarks are the throughput numbers the Phase 7 load item asks for.
// They are not a production load test; they say what one extraction costs, so a
// deployment can size a worker instead of guessing.

func BenchmarkTextMarkdown(b *testing.B) {
	var builder strings.Builder
	for i := 0; i < 200; i++ {
		builder.WriteString("# Week ")
		builder.WriteString(strings.Repeat("1", 1))
		builder.WriteString("\n\nLimits and continuity for this section.\n\n")
	}
	data := []byte(builder.String())
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Text(data, "text/markdown", Limits{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTextDOCX(b *testing.B) {
	var paragraphs []docxPara
	for i := 0; i < 100; i++ {
		paragraphs = append(paragraphs, docxPara{style: "Heading1", text: "Week 1"})
		paragraphs = append(paragraphs, docxPara{text: "Limits and continuity."})
	}
	data := buildDOCX(b, paragraphs)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Text(data, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Limits{}); err != nil {
			b.Fatal(err)
		}
	}
}
