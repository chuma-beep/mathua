package probability

import (
	"math/big"
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/exact"
)

// The predictive items used to ask only for the numerator and denominator of a
// single trial. The second now computes the two-trial numerator, where the
// parameter uncertainty is visible, and the third asks whether squaring the
// one-step value is valid, which it is not.
func TestPredictiveDistinguishesParameterUncertainty(t *testing.T) {
	two := regexp.MustCompile(`Beta\((\d+),(\d+)\) prior and (\d+) successes and (\d+) failures`)
	for i := 0; i < 200; i++ {
		p := w6Predictive(2)
		m := two.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp2 question not in the expected form: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		s, _ := strconv.Atoi(m[3])
		f, _ := strconv.Atoi(m[4])
		alpha, beta := a+s, b+f
		total := alpha + beta
		want := new(big.Rat).SetFrac(big.NewInt(int64(alpha*(alpha+1))), big.NewInt(int64(total*(total+1))))
		got, err := exact.Parse(p.Answer)
		if err != nil || got.Cmp(want) != 0 {
			t.Fatalf("two-trial predictive should be %s, got %s (%v)", exact.Format(want), p.Answer, err)
		}
	}

	for i := 0; i < 50; i++ {
		p := w6Predictive(3)
		m := two.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp3 question not in the expected form: %q", p.Question)
		}
		b, _ := strconv.Atoi(m[2])
		f, _ := strconv.Atoi(m[4])
		alpha := 0
		if a, err := strconv.Atoi(m[1]); err == nil {
			_ = a
		}
		_ = alpha
		got, err := exact.Parse(p.Answer)
		if err != nil {
			t.Fatalf("kp3 answer %q is not exact: %v", p.Answer, err)
		}
		if got.Sign() <= 0 || got.Cmp(big.NewRat(1, 1)) >= 0 {
			t.Fatalf("a failure probability should lie strictly between zero and one, got %s", p.Answer)
		}
		_ = b
		_ = f
	}
}
