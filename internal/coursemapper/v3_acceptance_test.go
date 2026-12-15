package coursemapper

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Section 16 & 17 acceptance tests for Course Mapper v3.
// All committed fixtures are synthetic so no copyrighted third-party PDF is
// stored in the public MIT repository. Local real PDFs can be exercised by
// setting MATHUA_CORPUS_DIR=/path/to/local/pdfs.

func TestV3OxfordNestedPaperBlocksAndRescue(t *testing.T) {
	dag := mustLoadDAG(t)
	mapper := NewMapper(dag)

	oxford := `
Oxford Mathematics Part A Synopses

Paper A0: Linear Algebra
Vector Spaces
- Basis and dimension
- Linear transformations
- Eigenvalues and eigenvectors
- Inner product spaces

Paper A1: Differential Equations
Ordinary Differential Equations
- First-order linear differential equations
- Second-order linear differential equations
- Laplace transforms

Paper A2: Metric Spaces and Complex Analysis
Metric Spaces
- Metric spaces
- Completeness and compactness
- Continuity in metric spaces
Complex Analysis
- Cauchy-Riemann equations
- Cauchy's integral theorem
- Residues and the residue theorem

Paper ASO: Short Options
Group Theory
- Subgroups and cosets
- Lagrange's theorem
- Quotient groups
Number Theory
- Modular arithmetic
- Quadratic reciprocity
Graph Theory
- Trees and spanning trees
- Planar graphs
Special Seminar Topic
Definition: we apply the chain rule and Taylor series and the mean value theorem inside this seminar.
`
	doc, _, err := Extract([]byte(oxford), 200)
	if err != nil {
		t.Fatalf("Extract Oxford fixture: %v", err)
	}
	if doc.Origin != OriginOutline {
		t.Fatalf("origin = %q, want outline", doc.Origin)
	}
	topics := mapper.MapDocument(doc)
	if len(topics) < 15 {
		t.Fatalf("expected at least 15 nested topics, got %d", len(topics))
	}

	mappedCount := 0
	rescued := false
	for _, tp := range topics {
		// Invariant I1: every placed concept id exists in the corpus.
		if tp.ConceptID != "" {
			mappedCount++
			if dag.Concept(tp.ConceptID) == nil {
				t.Fatalf("invariant I1 violated: unknown concept %q", tp.ConceptID)
			}
		}
		// Invariant I2: nothing confirmed without learner action.
		if tp.StudentConfirmed || tp.Status == TopicConfirmed {
			t.Fatalf("invariant I2 violated: topic %q was auto-confirmed", tp.Name)
		}
		// Invariant I6: every row carries a source location.
		if strings.TrimSpace(tp.SourceLocation) == "" {
			t.Fatalf("invariant I6 violated: topic %q has empty source location", tp.Name)
		}
		if tp.ConceptID == "" && len(tp.Suggested) > 0 {
			rescued = true
			if len(tp.Suggested) > 3 {
				t.Fatalf("R5.3 violated: got %d suggestions, want at most 3", len(tp.Suggested))
			}
			for _, cand := range tp.Suggested {
				if dag.Concept(cand.ConceptID) == nil {
					t.Fatalf("invariant I1 violated in rescue candidate %q", cand.ConceptID)
				}
			}
		}
	}
	if mappedCount < 12 {
		t.Fatalf("expected at least 12 mapped topics, got %d of %d", mappedCount, len(topics))
	}
	if !rescued {
		t.Fatalf("expected unplaced seminar topic to receive rescue candidates")
	}
}

func TestV3CambridgeProseMentionsOrigin(t *testing.T) {
	dag := mustLoadDAG(t)
	mapper := NewMapper(dag)

	// Dense prose with no outline or schedule (Direction B).
	cambridge := `
In this lecture sequence we develop rigorous calculus and algebra through prose discussion.
Definition: the mean value theorem connects the instantaneous derivative to the average rate of change.
Example: using the chain rule on composite functions illustrates differentiation rules.
We define the Taylor series and compute the Maclaurin series for exponential functions.
Worked example: integration by parts reduces logarithmic integrals, and we also apply the trapezoidal rule and Simpson's rule.
In linear algebra we define eigenvalues and eigenvectors and discuss vector spaces and determinants.
Example: Gaussian elimination solves linear systems and we prove the rank-nullity theorem.
We define partial derivatives and total differentials, and apply Green's theorem and Stokes' theorem.
Finally, definition: modular arithmetic and Bayes' theorem appear in discrete and probability lectures.
`
	doc, _, err := Extract([]byte(cambridge), 200)
	if err != nil {
		t.Fatalf("Extract Cambridge prose: %v", err)
	}
	topics := mapper.MapDocument(doc)
	if doc.Origin != OriginMentions {
		t.Fatalf("origin = %q, want mentions", doc.Origin)
	}
	if len(topics) < 8 {
		t.Fatalf("expected at least 8 concepts found in prose, got %d (%+v)", len(topics), topics)
	}
	for _, tp := range topics {
		if tp.ConceptID == "" || dag.Concept(tp.ConceptID) == nil {
			t.Fatalf("invariant I1 violated: %+v", tp)
		}
		if tp.Mentions < 1 || strings.TrimSpace(tp.Evidence) == "" {
			t.Fatalf("R4.12 violated: missing mentions/evidence on %+v", tp)
		}
		if !strings.Contains(tp.SourceLocation, "found in text") {
			t.Fatalf("invariant I6 violated: %q", tp.SourceLocation)
		}
	}
}

func TestV3LSESparseDescriptorNoJunk(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))

	lse := `
MODULE LEVEL: 4
Page 1 of 2
Course convenor: Dr. A. Example
Office hours: Tuesdays 14:00 to 16:00
Assessment: 100% written examination in summer term.
This module introduces students to differential calculus and linear algebra.
Definition: we study partial derivatives and eigenvalues.
Page 2 of 2
`
	doc, _, err := Extract([]byte(lse), 200)
	if err != nil {
		t.Fatalf("Extract LSE descriptor: %v", err)
	}
	topics := mapper.MapDocument(doc)
	if len(topics) > 4 {
		t.Fatalf("expected at most 4 concepts from sparse descriptor, got %d (%+v)", len(topics), topics)
	}
	for _, tp := range topics {
		low := strings.ToLower(tp.Name)
		if strings.Contains(low, "page 1") || strings.Contains(low, "module level") || strings.Contains(low, "office hours") {
			t.Fatalf("junk row leaked into LSE descriptor: %q", tp.Name)
		}
	}
}

func TestV3MentionsScanPerformanceUnderOneSecondFor300KChars(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	para := "Definition: the mean value theorem and the chain rule and Taylor series and eigenvalues appear in worked examples of calculus and linear algebra. "
	var b strings.Builder
	for b.Len() < 300000 {
		b.WriteString(para)
		b.WriteByte('\n')
	}
	seg := Segment{Page: 1, EndPage: 150, Text: b.String()}
	start := time.Now()
	res := mapper.ScanMentions([]Segment{seg})
	elapsed := time.Since(start)
	if elapsed > time.Second {
		t.Fatalf("300k-char mentions scan took %v, budget is < 1s", elapsed)
	}
	if len(res.Accepted) < 3 {
		t.Fatalf("expected accepted concepts in 300k scan, got %d", len(res.Accepted))
	}
}

func TestV3LocalCorpusWhenConfigured(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("MATHUA_CORPUS_DIR"))
	if dir == "" {
		t.Skip("MATHUA_CORPUS_DIR not set; skipping local third-party PDF corpus")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read MATHUA_CORPUS_DIR: %v", err)
	}
	mapper := NewMapper(mustLoadDAG(t))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		doc, _, err := Extract(data, 200)
		if err != nil {
			t.Errorf("%s: Extract error: %v", e.Name(), err)
			continue
		}
		topics := mapper.MapDocument(doc)
		mapped := 0
		for _, tp := range topics {
			if tp.ConceptID != "" {
				mapped++
			}
		}
		t.Logf("%s: origin=%s empty=%s topics=%d mapped=%d", e.Name(), doc.Origin, doc.EmptyReason, len(topics), mapped)
		if doc.Origin == "" {
			t.Errorf("%s: missing Origin", e.Name())
		}
		_ = fmt.Sprintf("%s", doc.Origin)
	}
}

func TestV3GlyphOnlyPDFClassifiedAsNoTextNeedsOCR(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	// Simulate an 11-page math-font PDF whose text stream is mostly Private Use
	// Area and replacement glyphs plus tiny page footers.
	noise := strings.Repeat("\uFFFD\uE001\uE002+=()^2 ", 60)
	doc := &ExtractedDocument{
		PageCount:   11,
		Diagnostics: []string{"format=pdf pages=11"},
		Segments: []Segment{
			{Page: 1, EndPage: 11, Text: "Page 1\n" + noise + "\nPage 2\n" + noise},
		},
	}
	topics := mapper.MapDocument(doc)
	if len(topics) != 0 {
		t.Fatalf("expected 0 topics on glyph-only doc, got %d", len(topics))
	}
	if doc.Origin != OriginEmpty || doc.EmptyReason != EmptyReasonNoText {
		t.Fatalf("got origin=%q empty_reason=%q, want empty/no_text", doc.Origin, doc.EmptyReason)
	}
	if !doc.NeedsOCR {
		t.Fatal("expected NeedsOCR=true for glyph-only PDF")
	}
}

func TestV3ZeroDirectionATopicsStillRunsDirectionB(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	doc := &ExtractedDocument{
		PageCount: 1,
		Topics:    nil,
		Segments: []Segment{
			{
				Page:    1,
				EndPage: 1,
				Text: "We define the chain rule for differentiating composite functions. " +
					"By the mean value theorem, a differentiable function attains its average rate of change. " +
					"For example, we compute Taylor series around zero.",
			},
		},
	}
	topics := mapper.MapDocument(doc)
	if doc.Origin != OriginMentions {
		t.Fatalf("origin = %q, want mentions", doc.Origin)
	}
	if len(topics) < 2 {
		t.Fatalf("expected at least 2 mention topics from zero-Topic doc, got %d", len(topics))
	}
}

func TestV3NoisyOutlinePromotesToMentionsWhileSmallSyllabusStaysOutline(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))

	// Noisy 5-row Direction A outline with only 1 accidental match while the prose
	// discusses 4+ real concepts -> promotes to mentions.
	noisy := &ExtractedDocument{
		PageCount: 2,
		Origin:    OriginOutline,
		Topics: []ExtractedTopic{
			{ID: "t1", Name: "Welcome to Week One Notes"},
			{ID: "t2", Name: "Things to Remember Before Friday"},
			{ID: "t3", Name: "Chain Rule"},
			{ID: "t4", Name: "Afternoon Discussion Prompt"},
			{ID: "t5", Name: "Closing Remarks and Logistics"},
		},
		Segments: []Segment{
			{
				Page:    1,
				EndPage: 2,
				Text: "We define the chain rule for composite functions. " +
					"We define the mean value theorem on closed intervals. " +
					"For example, integration by parts evaluates products. " +
					"In a worked example, we compute Taylor series and eigenvalues.",
			},
		},
	}
	promoted := mapper.MapDocument(noisy)
	if noisy.Origin != OriginMentions {
		t.Fatalf("noisy outline origin = %q, want mentions (topics=%d)", noisy.Origin, len(promoted))
	}
	if len(promoted) < 3 {
		t.Fatalf("expected >= 3 promoted topics, got %d", len(promoted))
	}

	// Small legitimate 2-topic syllabus with 1 mapped and 1 unplaced stays outline.
	small := &ExtractedDocument{
		PageCount: 1,
		Origin:    OriginOutline,
		Topics: []ExtractedTopic{
			{ID: "t1", Name: "Chain Rule"},
			{ID: "t2", Name: "Custom Departmental Seminar"},
		},
		Segments: []Segment{
			{
				Page:    1,
				EndPage: 1,
				Text:    "We define the chain rule, mean value theorem, integration by parts and Taylor series.",
			},
		},
	}
	kept := mapper.MapDocument(small)
	if small.Origin != OriginOutline {
		t.Fatalf("small valid syllabus origin = %q, want outline", small.Origin)
	}
	if len(kept) != 2 {
		t.Fatalf("small valid syllabus topics = %d, want 2", len(kept))
	}
}
