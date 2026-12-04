package calculus

import (
	"regexp"
	"strconv"
	"testing"
)

// TestPTestClaimsMatchTheExponent checks every computed p-integral claim
// against the p-test itself. The (0, 1] claim once marked x^{-1} through x^{-3}
// convergent, so a learner who answered correctly was graded wrong.
func TestPTestClaimsMatchTheExponent(t *testing.T) {
	claimShape := regexp.MustCompile(`^Does the integral of \$x\^\{-(\d+)(?:/(\d+))?\}\$ over \$(\(0, 1\]|\[\d+, \\infty\))\$ converge\?$`)
	for i := 0; i < 200; i++ {
		for _, c := range computedConceptClaims("calc.integral.p_test") {
			m := claimShape.FindStringSubmatch(c.question)
			if m == nil {
				t.Fatalf("unrecognised p-test claim %q", c.question)
			}
			num, _ := strconv.Atoi(m[1])
			den := 1
			if m[2] != "" {
				den, _ = strconv.Atoi(m[2])
			}
			// Near 0 the integral converges iff p < 1; towards infinity iff p > 1.
			converges := num > den
			if m[3] == "(0, 1]" {
				converges = num < den
			}
			want := "no"
			if converges {
				want = "yes"
			}
			if c.correct != want {
				t.Fatalf("%q is marked %q, want %q", c.question, c.correct, want)
			}
		}
	}
}
