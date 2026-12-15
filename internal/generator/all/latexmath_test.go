package all

// Regression tests for the LaTeX over-escape defect found in the curriculum
// audit: a math span whose entire content is a number canonicalises to
// literal dollars, so a learner reads "$16$" instead of 16.
//
// The classifier test pins the rule itself. The generated-math test is the
// corpus-wide ratchet: every registered generator is sampled at three
// difficulties and both fields are canonicalised exactly as the server does.
// A single regenerated instance that writes a numeral inside math fails the
// build, which is the point, the audit found 59 such generators and the
// fix must not quietly come back.

import (
	"fmt"
	"math/rand"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/chuma-beep/latexnorm"
	"github.com/chuma-beep/mathua/internal/latex"
	"github.com/chuma-beep/mathua/internal/solutions"
)

// overescapedNumber matches a paired escaped number, which is the undefined
// rendering: \$16\$ is rendered as the characters $16$ rather than as 16.
var overescapedNumber = regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)

// overescapedHit returns the first paired escaped number in s, or "". A
// closer that is the first character of a display opener (\$5$$) is not a
// pair, which is the same exception the canonicaliser uses.
func overescapedHit(s string) string {
	for _, loc := range overescapedNumber.FindAllStringIndex(s, -1) {
		if loc[1] < len(s) && s[loc[1]] == '$' {
			continue
		}
		return s[loc[0]:loc[1]]
	}
	return ""
}

func TestOverescapedNumberClassifier(t *testing.T) {
	// A closed numeric span is math by construction. A price is written with a
	// single opening dollar and no closer, so it is handled separately below.
	cases := []struct{ in, want string }{
		{`\(1\)`, ""},
		{`\(0\)`, ""},
		{`$1$`, ""},
		{`\(16\) points`, ""},
		// A minus sign is another token, so a negative number is not over-escaped.
		{`\(-3\)`, ""},
		{`price \$5 and \$7`, ""},
		{`\(\frac{1}{2}\)`, ""},
		{`\(4p = 3\)`, ""},
		{`\(x = 1\)`, ""},
		{`\(360^{\circ}\)`, ""},
		{`about 50% of the time`, ""},
		{`\(50\%\)`, ""},
		{`\(12.5\%\)`, ""},
		{`The answer is 16.`, ""},
	}
	for _, tc := range cases {
		out := latex.Canonicalize(tc.in, latex.Generators)
		if got := overescapedHit(out); got != tc.want {
			t.Errorf("Canonicalize(%q) = %q, flagged %q, want %q", tc.in, out, got, tc.want)
		}
	}
}

// seedGlobalRandPerTest makes rand.Seed effective for the rest of t, so every
// run samples the same instances. Generators draw from the global math/rand,
// and since Go 1.24 rand.Seed is a no-op unless randseednop=0: without this
// the corpus tests sample differently on every run, and a rare offending
// branch fails one CI run and passes the next.
func seedGlobalRandPerTest(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
}

func TestGeneratedMathAvoidsOverescapedNumbers(t *testing.T) {
	seedGlobalRandPerTest(t)
	const perDifficulty = 5
	reg := Registry()
	ids := reg.Concepts()
	sort.Strings(ids)

	var offenders []string
	for i, id := range ids {
		for di, difficulty := range []float64{0.12, 0.5, 0.9} {
			for k := 0; k < perDifficulty; k++ {
				rand.Seed(int64(i*1000 + di*100 + k))
				p, err := reg.Generate(id, difficulty)
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				for _, field := range []string{p.Question, p.Explanation} {
					out := latex.Canonicalize(field, latex.Generators)
					if hit := overescapedHit(out); hit != "" {
						offenders = append(offenders, fmt.Sprintf("%s (%s)", id, hit))
					}
				}
			}
		}
	}
	if len(offenders) > 0 {
		shown := offenders
		if len(shown) > 10 {
			shown = shown[:10]
		}
		t.Fatalf("%d generated strings canonicalise a lone number into literal dollars; write bare numerals as text: %s",
			len(offenders), strings.Join(shown, "; "))
	}
}

// Notation that only means something to KaTeX, found in prose where KaTeX
// never sees it. The learner reads it as source: "S_{4}", "x^2 - 2", "a_n",
// "\mathbb{R}^2". Diagnostic-test reports described these questions as
// LaTeX that did not render.
var (
	proseBracedScript = regexp.MustCompile(`[\^_]\{`)
	// A script without braces: "x^2", "(1+i)^n", "sin^2 x", "a_n", "K_5",
	// "phi_X". An underscore is only notation after a short name, so an
	// identifier such as "snake_case" is not one.
	proseScript  = regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand = regexp.MustCompile(`\\[A-Za-z]+`)
	// Two asterisks between non-space characters in one paragraph pair into
	// markdown emphasis: "AB*CD + BC*DA" renders CD + BC in italics and loses
	// both signs.
	proseEmphasisPair = regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	// Bold the author meant. Explanations use it to stress a word.
	markdownStrong = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	// An answer-format hint. The learner types ASCII there, so "(enter like
	// 2^n)" is an instruction to follow, not notation to typeset.
	answerHint = regexp.MustCompile(`(?i)\((?:enter|type|use|answer)\b[^()]*\)`)
	// An inline span Canonicalize took for a price and escaped into literal
	// dollars. Prices start with a digit and run into words; these are math
	// with no ASCII marker the price rule recognises: "$x ≥ 1$", "$3 A$".
	escapedPair  = regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped  = regexp.MustCompile(`^[0-9]`)
	numberTimesV = regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
)

// proseLatexHit returns the first piece of math notation a question shows the
// learner as raw text, or "". Only the stem is checked: the option block is
// drawn as buttons, and the client wraps option text that carries a command.
func proseLatexHit(question string) string {
	stem := question
	if cut := strings.Index(stem, "\n\nA) "); cut >= 0 {
		stem = stem[:cut]
	}
	return rawNotationHit(stem, proseBracedScript, proseScript, proseCommand, proseEmphasisPair)
}

// explanationLatexHit is proseLatexHit for an explanation, which has no
// option block and may use **bold** on purpose. Unbraced scripts ("x^2" in
// prose) are not checked here yet, because many explanations still write
// them.
func explanationLatexHit(explanation string) string {
	return rawNotationHit(markdownStrong.ReplaceAllString(explanation, "$1"),
		proseBracedScript, proseCommand, proseEmphasisPair)
}

func rawNotationHit(text string, proseShapes ...*regexp.Regexp) string {
	for _, m := range escapedPair.FindAllStringSubmatch(text, -1) {
		if !priceShaped.MatchString(m[1]) || numberTimesV.MatchString(m[1]) {
			return m[0]
		}
	}
	for _, r := range latexnorm.Scan(answerHint.ReplaceAllString(text, "")) {
		if r.Kind != latexnorm.Prose {
			continue
		}
		for _, re := range proseShapes {
			if loc := re.FindStringIndex(r.Content); loc != nil {
				from := max(loc[0]-12, 0)
				to := min(loc[1]+12, len(r.Content))
				return r.Content[from:to]
			}
		}
	}
	return ""
}

func TestProseLatexClassifier(t *testing.T) {
	cases := []struct {
		in   string
		flag bool
	}{
		{`What is the order of S_{4}?`, true},
		{`Does the integral of x^{-2} converge?`, true},
		{`Let S \subset \mathbb{R}^2 be finite.`, true},
		{`By B\u00e9zout's identity`, true},
		{`What is AB*CD + BC*DA?`, true},
		{"(a) 0*q = 0 is true.\n(b) 0*q = 1 is false.", true},
		{`For $f(x) = 2$ when $x ≥ 1$, what is it?`, true},
		{`What is the eigenvalue of $3 A$?`, true},
		{`Is x^2 - 2 irreducible?`, true},
		{`Is the sequence a_n = 1/n bounded?`, true},
		{`How many edges does K_5 have?`, true},
		{`Does sin^2 x + cos^2 x equal 1?`, true},
		{`What is the value of 10^4?`, true},
		{`Solve x^(1/3) = 2 for x.`, true},
		{`What is phi_X(0)?`, true},
		{`What is the order of $S_{4}$?`, false},
		{`Is $\sum x^n/n^{3}$ convergent?`, false},
		{`A shirt costs $9 to buy and $4 to ship.`, false},
		{`Enter an exact multiple of pi, such as 24*pi.`, false},
		{`What is the general term? (enter like 2^n)`, false},
		{`Write it in scientific notation (type like 3.7x10^4).`, false},
		{`Name the snake_case field.`, false},
		{"Pick one.\n\nA) $x^{2}$\n\nB) \\mathbb{Q}", false},
	}
	for _, tc := range cases {
		out := latex.Canonicalize(tc.in, latex.Generators)
		if got := proseLatexHit(out); (got != "") != tc.flag {
			t.Errorf("proseLatexHit(%q) = %q, want flagged=%v", out, got, tc.flag)
		}
	}
}

// Every registered generator is sampled at the difficulties the diagnostic
// probes with (0.3, 0.6, 0.8) and at the top of the range. Write the notation
// inside $...$ with KaTeX commands, never as bare source in prose.
func TestGeneratedQuestionsKeepLatexInsideMath(t *testing.T) {
	seedGlobalRandPerTest(t)
	const perDifficulty = 8
	reg := Registry()
	ids := reg.Concepts()
	sort.Strings(ids)

	var offenders []string
	for i, id := range ids {
		for di, difficulty := range []float64{0.3, 0.6, 0.8, 0.95} {
			for k := 0; k < perDifficulty; k++ {
				rand.Seed(int64(i*1000 + di*100 + k))
				p, err := reg.Generate(id, difficulty)
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				if hit := proseLatexHit(p.Question); hit != "" {
					offenders = append(offenders, fmt.Sprintf("%s (%q)", id, hit))
					break
				}
			}
		}
	}
	if len(offenders) > 0 {
		t.Fatalf("%d generated questions show math notation as raw text:\n%s",
			len(offenders), strings.Join(offenders, "\n"))
	}
}

func TestExplanationLatexClassifier(t *testing.T) {
	cases := []struct {
		in   string
		flag bool
	}{
		{`Subgoal 1: Set up.\nSubgoal 2: Solve.`, true},
		{`You are evaluating 3 + 3 \times 2.`, true},
		{`The numerator is 1*4 - 2*1 = 2.`, true},
		{`The coefficient is a_{-1}.`, true},
		{`So K_5 is not planar.`, false},
		{"Subgoal 1: Set up.\nSubgoal 2: Solve.", false},
		{`Multiply top and bottom by the **same** number.`, false},
		{`Then $x^{2}$ is continuous on $[0, 1]$.`, false},
	}
	for _, tc := range cases {
		out := latex.Canonicalize(tc.in, latex.Generators)
		if got := explanationLatexHit(out); (got != "") != tc.flag {
			t.Errorf("explanationLatexHit(%q) = %q, want flagged=%v", out, got, tc.flag)
		}
	}
}

// Explanations are checked as the learner is served them: a corpus schema
// interpolated with the instance's facts where one exists, otherwise the
// generator's own text.
func TestServedExplanationsKeepLatexInsideMath(t *testing.T) {
	seedGlobalRandPerTest(t)
	const perDifficulty = 8
	sol, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := Registry()
	reg.SetSolutions(sol)
	ids := reg.Concepts()
	sort.Strings(ids)

	var offenders []string
	for i, id := range ids {
		for di, difficulty := range []float64{0.3, 0.6, 0.8, 0.95} {
			for k := 0; k < perDifficulty; k++ {
				rand.Seed(int64(i*1000 + di*100 + k))
				p, err := reg.Generate(id, difficulty)
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				if hit := explanationLatexHit(p.Explanation); hit != "" {
					offenders = append(offenders, fmt.Sprintf("%s (%q)", id, hit))
					break
				}
			}
		}
	}
	if len(offenders) > 0 {
		t.Fatalf("%d served explanations show math notation as raw text:\n%s",
			len(offenders), strings.Join(offenders, "\n"))
	}
}
