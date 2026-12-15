package optimization

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The old active-constraint items restated the slack or the active equality, and
// the old ADMM items averaged values instead of running an update. These checks
// recompute every rewritten item from the numbers it publishes.
func TestBatch5PracticeRecomputes(t *testing.T) {
	reg := wave11Registry(t)

	xUpdate := regexp.MustCompile(`\$?a = (\d+)\$?, \$?z = (\d+)\$? and \$?u = (\d+)\$?`)
	dualUpdate := regexp.MustCompile(`\$?u = (-?\d+)\$?, \$?x = (-?\d+)\$? and \$?z = (-?\d+)\$?`)
	dualResidual := regexp.MustCompile(`(?:ρ|\$\\rho) = (\d+)\$?, \$?z_(?:old|\{\\text\{old\}\}) = (-?\d+)\$? and \$?z_(?:new|\{\\text\{new\}\}) = (-?\d+)\$?`)

	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("optim.admm", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		m := xUpdate.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp1 question not in the expected form: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		z, _ := strconv.Atoi(m[2])
		u, _ := strconv.Atoi(m[3])
		num := 2*a + z - u
		if num%3 != 0 {
			t.Fatalf("numerator %d does not divide by 3, so the answer is not exact", num)
		}
		if p.Answer != strconv.Itoa(num/3) {
			t.Fatalf("x-update should be %d, got %s", num/3, p.Answer)
		}

		p, err = reg.GenerateContext("optim.admm", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		m = dualUpdate.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp2 question not in the expected form: %q", p.Question)
		}
		u, _ = strconv.Atoi(m[1])
		x, _ := strconv.Atoi(m[2])
		z, _ = strconv.Atoi(m[3])
		if p.Answer != strconv.Itoa(u+x-z) {
			t.Fatalf("dual update should be %d, got %s", u+x-z, p.Answer)
		}

		p, err = reg.GenerateContext("optim.admm", generator.GeneratorContext{KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		m = dualResidual.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp3 question not in the expected form: %q", p.Question)
		}
		rho, _ := strconv.Atoi(m[1])
		old, _ := strconv.Atoi(m[2])
		newer, _ := strconv.Atoi(m[3])
		if p.Answer != strconv.Itoa(rho*(old-newer)) {
			t.Fatalf("dual residual should be %d, got %s", rho*(old-newer), p.Answer)
		}
	}

	stationarity := regexp.MustCompile(`derivative -(\d+) in x, .* derivative (\d+) in x`)
	quadraticMultiplier := regexp.MustCompile(`Minimise \$?\(x - (\d+)\)\^2\$? subject to \$?x = (\d+)\$?`)
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("optim.active_constraint", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		m := stationarity.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp2 question not in the expected form: %q", p.Question)
		}
		c, _ := strconv.Atoi(m[1])
		a, _ := strconv.Atoi(m[2])
		if c%a != 0 {
			t.Fatalf("multiplier %d/%d is not an integer", c, a)
		}
		if p.Answer != strconv.Itoa(c/a) {
			t.Fatalf("multiplier should be %d, got %s", c/a, p.Answer)
		}

		p, err = reg.GenerateContext("optim.active_constraint", generator.GeneratorContext{KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		m = quadraticMultiplier.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp3 question not in the expected form: %q", p.Question)
		}
		pv, _ := strconv.Atoi(m[1])
		qv, _ := strconv.Atoi(m[2])
		if pv <= qv {
			t.Fatalf("unconstrained minimiser %d should lie above the constraint %d", pv, qv)
		}
		if p.Answer != strconv.Itoa(2*(pv-qv)) {
			t.Fatalf("multiplier should be 2(%d-%d) = %d, got %s", pv, qv, 2*(pv-qv), p.Answer)
		}
	}
}

// Batch 6 replaced the adadelta and adamw arithmetic with the update steps these
// methods actually perform, so the answers are recomputed from the published
// numbers rather than checked for being integers.
func TestBatch6PracticeRecomputes(t *testing.T) {
	reg := wave11Registry(t)

	ema := regexp.MustCompile(`accumulated squared gradient (\d+) and sees gradient (\d+)`)
	step := regexp.MustCompile(`(?:sqrt\(E\[dx\^2\]\)|\$\\sqrt\{E\[dx\^2\]\}) = (\d+)\$?, (?:sqrt\(E\[g\^2\]\)|\$\\sqrt\{E\[g\^2\]\}) = (\d+)\$? and gradient (\d+)`)
	newAvg := regexp.MustCompile(`step \$?dx = (\d+)\$?, Adadelta updates the squared-update average .*with \$?E_(?:old|\{\\text\{old\}\}) = (\d+)\$?`)
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("optim.adadelta", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatalf("adadelta kp1: %v", err)
		}
		m := ema.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("adadelta kp1 question not in the expected form: %q", p.Question)
		}
		old, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		if want := strconv.Itoa(old/2 + g*g/2); p.Answer != want {
			t.Fatalf("adadelta kp1 answer %s, want %s", p.Answer, want)
		}

		p, err = reg.GenerateContext("optim.adadelta", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatalf("adadelta kp2: %v", err)
		}
		m = step.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("adadelta kp2 question not in the expected form: %q", p.Question)
		}
		num, _ := strconv.Atoi(m[1])
		den, _ := strconv.Atoi(m[2])
		g, _ = strconv.Atoi(m[3])
		if num%den != 0 {
			t.Fatalf("adadelta kp2 draws %d/%d, which is not a whole step", num, den)
		}
		if want := strconv.Itoa(-(num / den) * g); p.Answer != want {
			t.Fatalf("adadelta kp2 answer %s, want %s", p.Answer, want)
		}

		p, err = reg.GenerateContext("optim.adadelta", generator.GeneratorContext{KPOrdinal: 3})
		if err != nil {
			t.Fatalf("adadelta kp3: %v", err)
		}
		m = newAvg.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("adadelta kp3 question not in the expected form: %q", p.Question)
		}
		dx, _ := strconv.Atoi(m[1])
		old, _ = strconv.Atoi(m[2])
		if want := strconv.Itoa(old/2 + dx*dx/2); p.Answer != want {
			t.Fatalf("adadelta kp3 answer %s, want %s", p.Answer, want)
		}
	}

	decay := regexp.MustCompile(`eta = 1/(\d+) and lambda = (\d+)/10 .*theta = (\d+)`)
	ratio := regexp.MustCompile(`c = sqrt\(vhat\) \+ eps = (\d+)`)
	coupled := regexp.MustCompile(`Coordinate A has gradient magnitude (\d+) and coordinate B has gradient magnitude (\d+)`)
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("optim.adamw", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatalf("adamw kp1: %v", err)
		}
		m := decay.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("adamw kp1 question not in the expected form: %q", p.Question)
		}
		den, _ := strconv.Atoi(m[1])
		lam, _ := strconv.Atoi(m[2])
		theta, _ := strconv.Atoi(m[3])
		if theta%(den*10) != 0 {
			t.Fatalf("adamw kp1 weight %d is not a multiple of %d", theta, den*10)
		}
		if want := strconv.Itoa(lam * (theta / den)); p.Answer != want {
			t.Fatalf("adamw kp1 answer %s, want %s", p.Answer, want)
		}

		p, err = reg.GenerateContext("optim.adamw", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatalf("adamw kp2: %v", err)
		}
		m = ratio.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("adamw kp2 question not in the expected form: %q", p.Question)
		}
		if p.Answer != m[1] {
			t.Fatalf("adamw kp2 answer %s, want the denominator %s", p.Answer, m[1])
		}

		p, err = reg.GenerateContext("optim.adamw", generator.GeneratorContext{KPOrdinal: 3})
		if err != nil {
			t.Fatalf("adamw kp3: %v", err)
		}
		m = coupled.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("adamw kp3 question not in the expected form: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		want := "1"
		if b < a {
			want = "2"
		}
		if p.Answer != want {
			t.Fatalf("gradients %d and %d: the smaller-gradient coordinate is shrunk more, want %s got %s", a, b, want, p.Answer)
		}
	}
}
