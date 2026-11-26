package probability

import (
	"regexp"
	"strconv"
	"testing"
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
		s, _ := strconv.Atoi(m[3])
		if p.Answer != strconv.Itoa((a+s)*(a+s+1)) {
			t.Fatalf("two-trial numerator is (%d)(%d), got answer %s", a+s, a+s+1, p.Answer)
		}
	}

	for i := 0; i < 50; i++ {
		p := w6Predictive(3)
		if p.Answer != "0" {
			t.Fatalf("two futures are not the square of one future, got answer %s", p.Answer)
		}
	}
}
