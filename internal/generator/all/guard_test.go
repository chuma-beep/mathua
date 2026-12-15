package all

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// TestNoConceptIsRegisteredTwice fails when two generator packages claim the same concept.
//
// Every generator package ignores the error from Register, which is why a collision produced no
// symptom: the first registration won, the second implementation was unreachable and its tests
// still passed because they built the type directly. The six basic combinatorics counts were
// registered by both `discrete` and `combinatorics` on 23 October 2026, and only a probe of the
// registry showed which one a learner actually got.
func TestNoConceptIsRegisteredTwice(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)

	dups := reg.Duplicates()
	if len(dups) == 0 {
		return
	}
	t.Fatalf("two generators claim the same concept: %s\nKeep one registration and delete the other implementation, or rename the concept.",
		strings.Join(dups, ", "))
}

var (
	guardYesNoStemRE  = regexp.MustCompile(`(?i)\(yes/no:`)
	guardAnswerLeakRE = regexp.MustCompile(`(?i)with\s+[a-z]\s*=\s*\d+[^?]*equals\s+[a-z]\b`)
	guardDoubledTheRE = regexp.MustCompile(`(?i)\bthe the\b`)
	guardNaNInfRE     = regexp.MustCompile(`\b(NaN|[+-]Inf)\b`)
)

// TestGlobalProblemQualityGuards sweeps every registered concept across KP 1-3
// to prevent classes of bugs surfaced by learner reports from returning:
//   - 64-bit integer overflow or NaN/Inf answers (report 554)
//   - "(yes/no: ...)" stems on numeric questions (report 545)
//   - "with k=... equals k" answer leaks (report 555)
//   - count-pool questions where (b) starts on a new line while (a) stays inline (report 548)
//   - doubled "the the" prose typos in generated text (report 531)
func TestGlobalProblemQualityGuards(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)

	ids := reg.Concepts()
	sort.Strings(ids)
	if len(ids) < 1000 {
		t.Fatalf("only %d registered concepts; expected full registry", len(ids))
	}

	var failures []string
	record := func(id string, kp int, msg string) {
		if len(failures) < 60 {
			failures = append(failures, fmt.Sprintf("%s (kp%d): %s", id, kp, msg))
		}
	}

	// Maximum exact integer representable in IEEE-754 float64 (2^53 - 1).
	// Any integer answer beyond this also loses precision in JS/JSON/float graders
	// and usually signals an unbounded factorial or power that can overflow int64.
	const maxExactInt = 9_007_199_254_740_991

	for _, id := range ids {
		gen, err := reg.Get(id)
		if err != nil {
			continue
		}
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 12; draw++ {
				p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				qLower := strings.ToLower(p.Question)

				if guardNaNInfRE.MatchString(p.Answer) || guardNaNInfRE.MatchString(p.Question) {
					record(id, kp, fmt.Sprintf("NaN/Inf in problem: q=%q a=%q", p.Question, p.Answer))
					break
				}
				if n, err := strconv.ParseInt(strings.TrimSpace(p.Answer), 10, 64); err == nil {
					if n == math.MinInt64 || n > maxExactInt || n < -maxExactInt {
						record(id, kp, fmt.Sprintf("integer answer overflows float64 exactness (%d): q=%q", n, p.Question))
						break
					}
					if n <= 0 && (strings.Contains(qLower, "how many subsets") ||
						strings.Contains(qLower, "how many binary relations") ||
						strings.Contains(qLower, "in how many ways") ||
						strings.Contains(qLower, "what is its order") ||
						strings.Contains(qLower, "how many elements does")) {
						record(id, kp, fmt.Sprintf("non-positive count (%d, likely int64 overflow): q=%q", n, p.Question))
						break
					}
				}
				if guardYesNoStemRE.MatchString(p.Question) {
					record(id, kp, fmt.Sprintf("awkward (yes/no:) stem: %q", p.Question))
					break
				}
				if guardAnswerLeakRE.MatchString(p.Question) {
					record(id, kp, fmt.Sprintf("answer leak in stem: %q", p.Question))
					break
				}
				if strings.Contains(p.Question, "\n(b) ") && !strings.Contains(p.Question, "\n(a) ") {
					record(id, kp, fmt.Sprintf("count-pool option (a) not on its own line: %q", p.Question))
					break
				}
				if guardDoubledTheRE.MatchString(p.Question) || guardDoubledTheRE.MatchString(p.Explanation) {
					record(id, kp, fmt.Sprintf("doubled 'the the' typo: q=%q ex=%q", p.Question, p.Explanation))
					break
				}
			}
		}
	}

	if len(failures) > 0 {
		t.Fatalf("global problem quality guards failed (%d+ issues):\n%s", len(failures), strings.Join(failures, "\n"))
	}
}
