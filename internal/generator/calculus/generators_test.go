package calculus

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func fuzzGen(t *testing.T, gen generator.Generator) {
	t.Helper()
	for i := 0; i < 100; i++ {
		d := rand.Float64()
		p := gen.Generate(generator.GeneratorContext{Difficulty: d})
		if p.Question == "" || p.Answer == "" || p.Explanation == "" {
			t.Errorf("empty field at difficulty=%.2f: q=%q a=%q e=%q", d, p.Question, p.Answer, p.Explanation)
		}
	}
}

func TestLimitConceptGen(t *testing.T)             { fuzzGen(t, &limitConceptGen{}) }
func TestLimitNumericGen(t *testing.T)             { fuzzGen(t, &limitNumericGen{}) }
func TestLimitPropertiesGen(t *testing.T)          { fuzzGen(t, &limitPropertiesGen{}) }
func TestLimitInfinityGen(t *testing.T)            { fuzzGen(t, &limitInfinityGen{}) }
func TestLimitContinuityGen(t *testing.T)          { fuzzGen(t, &limitContinuityGen{}) }
func TestDerivConceptGen(t *testing.T)             { fuzzGen(t, &derivConceptGen{}) }
func TestDerivPowerRuleGen(t *testing.T)           { fuzzGen(t, &derivPowerRuleGen{}) }
func TestDerivSumRuleGen(t *testing.T)             { fuzzGen(t, &derivSumRuleGen{}) }
func TestDerivProductRuleGen(t *testing.T)         { fuzzGen(t, &derivProductRuleGen{}) }
func TestDerivQuotientRuleGen(t *testing.T)        { fuzzGen(t, &derivQuotientRuleGen{}) }
func TestDerivChainRuleGen(t *testing.T)           { fuzzGen(t, &derivChainRuleGen{}) }
func TestDerivTrigGen(t *testing.T)                { fuzzGen(t, &derivTrigGen{}) }
func TestDerivExpLogGen(t *testing.T)              { fuzzGen(t, &derivExpLogGen{}) }
func TestDerivApplicationsGen(t *testing.T)        { fuzzGen(t, &derivApplicationsGen{}) }
func TestDerivOptimizationGen(t *testing.T)        { fuzzGen(t, &derivOptimizationGen{}) }
func TestIntegralIndefiniteGen(t *testing.T)       { fuzzGen(t, &integralIndefiniteGen{}) }
func TestIntegralPowerRuleGen(t *testing.T)        { fuzzGen(t, &integralPowerRuleGen{}) }
func TestIntegralSubstitutionGen(t *testing.T)     { fuzzGen(t, &integralSubstitutionGen{}) }
func TestIntegralDefiniteGen(t *testing.T)         { fuzzGen(t, &integralDefiniteGen{}) }
func TestIntegralFTCGen(t *testing.T)              { fuzzGen(t, &integralFTCGen{}) }
func TestIntegralAreaBetweenGen(t *testing.T)      { fuzzGen(t, &integralAreaBetweenGen{}) }
func TestIntegralVolumeGen(t *testing.T)           { fuzzGen(t, &integralVolumeGen{}) }
func TestDerivImplicitGen(t *testing.T)            { fuzzGen(t, &derivImplicitGen{}) }
func TestDerivRelatedRatesGen(t *testing.T)        { fuzzGen(t, &derivRelatedRatesGen{}) }
func TestIntegralPartsGen(t *testing.T)            { fuzzGen(t, &integralPartsGen{}) }
func TestIntegralPartialFractionsGen(t *testing.T) { fuzzGen(t, &integralPartialFractionsGen{}) }
func TestRolleGen(t *testing.T)                    { fuzzGen(t, &rolleGen{}) }
func TestMvtGen(t *testing.T)                      { fuzzGen(t, &mvtGen{}) }
func TestCauchyMVTGen(t *testing.T)                { fuzzGen(t, &cauchyMVTGen{}) }
func TestFermatGen(t *testing.T)                   { fuzzGen(t, &fermatGen{}) }
func TestDifferenceQuotientGen(t *testing.T)       { fuzzGen(t, &differenceQuotientGen{}) }
func TestDifferentialGen(t *testing.T)             { fuzzGen(t, &differentialGen{}) }
func TestConvexityGen(t *testing.T)                { fuzzGen(t, &convexityGen{}) }
func TestNonDiffGen(t *testing.T)                  { fuzzGen(t, &nonDiffGen{}) }
func TestPartialDerivGen(t *testing.T)             { fuzzGen(t, &partialDerivGen{}) }
func TestArcLengthGen(t *testing.T)                { fuzzGen(t, &arcLengthGen{}) }
func TestExpIntegralGen(t *testing.T)              { fuzzGen(t, &expIntegralGen{}) }
func TestImproperIntegralGen(t *testing.T)         { fuzzGen(t, &improperIntegralGen{}) }
func TestNumericalIntegralGen(t *testing.T)        { fuzzGen(t, &numericalIntegralGen{}) }
func TestRiemannCriteriaGen(t *testing.T)          { fuzzGen(t, &riemannCriteriaGen{}) }
func TestTrigIntegralsGen(t *testing.T)            { fuzzGen(t, &trigIntegralsGen{}) }
func TestTrigSubstitutionGen(t *testing.T)         { fuzzGen(t, &trigSubstitutionGen{}) }
func TestWeierstrassSubGen(t *testing.T)           { fuzzGen(t, &weierstrassSubGen{}) }
func TestLimitAlgebraGen(t *testing.T)             { fuzzGen(t, &limitAlgebraGen{}) }
func TestAsymptotesGen(t *testing.T)               { fuzzGen(t, &asymptotesGen{}) }
func TestBigOGen(t *testing.T)                     { fuzzGen(t, &bigOGen{}) }
func TestDiscontinuityGen(t *testing.T)            { fuzzGen(t, &discontinuityGen{}) }
func TestIndeterminateGen(t *testing.T)            { fuzzGen(t, &indeterminateGen{}) }
func TestLhopitalGen(t *testing.T)                 { fuzzGen(t, &lhopitalGen{}) }
func TestLittleOGen(t *testing.T)                  { fuzzGen(t, &littleOGen{}) }
func TestSqueezeGen(t *testing.T)                  { fuzzGen(t, &squeezeGen{}) }
func TestSupremumGen(t *testing.T)                 { fuzzGen(t, &supremumGen{}) }
func TestUniformContinuityGen(t *testing.T)        { fuzzGen(t, &uniformContinuityGen{}) }
func TestWeierstrassLimitGen(t *testing.T)         { fuzzGen(t, &weierstrassLimitGen{}) }
func TestSeqConceptGen(t *testing.T)               { fuzzGen(t, &seqConceptGen{}) }
func TestSeqConvergenceGen(t *testing.T)           { fuzzGen(t, &seqConvergenceGen{}) }
func TestCauchySeqGen(t *testing.T)                { fuzzGen(t, &cauchySeqGen{}) }
func TestMonotoneSeqGen(t *testing.T)              { fuzzGen(t, &monotoneSeqGen{}) }
func TestEulerSeqGen(t *testing.T)                 { fuzzGen(t, &eulerSeqGen{}) }
func TestFunctionSequencesGen(t *testing.T)        { fuzzGen(t, &functionSequencesGen{}) }
func TestSeriesConceptGen(t *testing.T)            { fuzzGen(t, &seriesConceptGen{}) }
func TestHarmonicSeriesGen(t *testing.T)           { fuzzGen(t, &harmonicSeriesGen{}) }
func TestPositiveTermsGen(t *testing.T)            { fuzzGen(t, &positiveTermsGen{}) }
func TestAlternatingSeriesGen(t *testing.T)        { fuzzGen(t, &alternatingSeriesGen{}) }
func TestIntegralTestGen(t *testing.T)             { fuzzGen(t, &integralTestGen{}) }
func TestRootTestGen(t *testing.T)                 { fuzzGen(t, &rootTestGen{}) }
func TestPowerSeriesGen(t *testing.T)              { fuzzGen(t, &powerSeriesGen{}) }
func TestTaylorSeriesGen(t *testing.T)             { fuzzGen(t, &taylorSeriesGen{}) }
func TestCauchyCriterionSeriesGen(t *testing.T)    { fuzzGen(t, &cauchyCriterionSeriesGen{}) }
func TestFourierSeriesGen(t *testing.T)            { fuzzGen(t, &fourierSeriesGen{}) }
func TestFunctionSeriesGen(t *testing.T)           { fuzzGen(t, &functionSeriesGen{}) }
func TestDerivTrigOtherGen(t *testing.T)           { fuzzGen(t, &derivTrigOtherGen{}) }
func TestDerivInverseTrigGen(t *testing.T)         { fuzzGen(t, &derivInverseTrigGen{}) }
func TestDerivGeneralExpGen(t *testing.T)          { fuzzGen(t, &derivGeneralExpGen{}) }
func TestDerivLogDiffGen(t *testing.T)             { fuzzGen(t, &derivLogDiffGen{}) }
func TestDerivHigherOrderGen(t *testing.T)         { fuzzGen(t, &derivHigherOrderGen{}) }
func TestDerivInverseFuncGen(t *testing.T)         { fuzzGen(t, &derivInverseFuncGen{}) }
func TestDerivCriticalPointsGen(t *testing.T)      { fuzzGen(t, &derivCriticalPointsGen{}) }
func TestDerivSecondTestGen(t *testing.T)          { fuzzGen(t, &derivSecondTestGen{}) }
func TestDerivInflectionGen(t *testing.T)          { fuzzGen(t, &derivInflectionGen{}) }
func TestDerivGlobalExtremaGen(t *testing.T)       { fuzzGen(t, &derivGlobalExtremaGen{}) }
func TestDerivCurveSketchGen(t *testing.T)         { fuzzGen(t, &derivCurveSketchGen{}) }
func TestDerivTangentLineGen(t *testing.T)         { fuzzGen(t, &derivTangentLineGen{}) }
func TestDerivLinearApproxGen(t *testing.T)        { fuzzGen(t, &derivLinearApproxGen{}) }
func TestDerivNewtonGen(t *testing.T)              { fuzzGen(t, &derivNewtonGen{}) }
func TestDerivErrorPropGen(t *testing.T)           { fuzzGen(t, &derivErrorPropGen{}) }
func TestDerivImplicitSecondGen(t *testing.T)      { fuzzGen(t, &derivImplicitSecondGen{}) }
func TestDerivChainPowerGen(t *testing.T)          { fuzzGen(t, &derivChainPowerGen{}) }
func TestDerivChainMultiGen(t *testing.T)          { fuzzGen(t, &derivChainMultiGen{}) }
func TestDerivGradientGen(t *testing.T)            { fuzzGen(t, &derivGradientGen{}) }
func TestDerivDirectionalGen(t *testing.T)         { fuzzGen(t, &derivDirectionalGen{}) }
func TestDerivPartialHigherGen(t *testing.T)       { fuzzGen(t, &derivPartialHigherGen{}) }
func TestDerivClairautGen(t *testing.T)            { fuzzGen(t, &derivClairautGen{}) }
func TestDerivTotalDiffGen(t *testing.T)           { fuzzGen(t, &derivTotalDiffGen{}) }
func TestDerivDiffContinuityGen(t *testing.T)      { fuzzGen(t, &derivDiffContinuityGen{}) }
func TestDerivJacobianGen(t *testing.T)            { fuzzGen(t, &derivJacobianGen{}) }
func TestIntegralNetChangeGen(t *testing.T)        { fuzzGen(t, &integralNetChangeGen{}) }
func TestIntegralVariableLimitsGen(t *testing.T)   { fuzzGen(t, &integralVariableLimitsGen{}) }
func TestIntegralMVTGen(t *testing.T)              { fuzzGen(t, &integralMVTGen{}) }
func TestIntegralWorkGen(t *testing.T)             { fuzzGen(t, &integralWorkGen{}) }
func TestIntegralCenterMassGen(t *testing.T)       { fuzzGen(t, &integralCenterMassGen{}) }
func TestIntegralSurfaceAreaGen(t *testing.T)      { fuzzGen(t, &integralSurfaceAreaGen{}) }
func TestIntegralTrapezoidGen(t *testing.T)        { fuzzGen(t, &integralTrapezoidGen{}) }
func TestIntegralSimpsonGen(t *testing.T)          { fuzzGen(t, &integralSimpsonGen{}) }
func TestIntegralImproperCompareGen(t *testing.T)  { fuzzGen(t, &integralImproperCompareGen{}) }
func TestIntegralPTestGen(t *testing.T)            { fuzzGen(t, &integralPTestGen{}) }
func TestRatioTestGen(t *testing.T)                { fuzzGen(t, &ratioTestGen{}) }
func TestGeometricSeriesGen(t *testing.T)          { fuzzGen(t, &geometricSeriesGen{}) }
func TestNthTermGen(t *testing.T)                  { fuzzGen(t, &nthTermGen{}) }
func TestTelescopingSeriesGen(t *testing.T)        { fuzzGen(t, &telescopingSeriesGen{}) }
func TestDirectCompareGen(t *testing.T)            { fuzzGen(t, &directCompareGen{}) }
func TestLimitCompareGen(t *testing.T)             { fuzzGen(t, &limitCompareGen{}) }
func TestAbsoluteConvergenceGen(t *testing.T)      { fuzzGen(t, &absoluteConvergenceGen{}) }
func TestAlternatingRemainderGen(t *testing.T)     { fuzzGen(t, &alternatingRemainderGen{}) }
func TestConvergenceRadiusGen(t *testing.T)        { fuzzGen(t, &convergenceRadiusGen{}) }
func TestEpsilonDeltaGen(t *testing.T)             { fuzzGen(t, &epsilonDeltaGen{}) }
func TestOneSidedLimitGen(t *testing.T)            { fuzzGen(t, &oneSidedLimitGen{}) }
func TestInfiniteLimitGen(t *testing.T)            { fuzzGen(t, &infiniteLimitGen{}) }
func TestSineLimitGen(t *testing.T)                { fuzzGen(t, &sineLimitGen{}) }
func TestExpLimitGen(t *testing.T)                 { fuzzGen(t, &expLimitGen{}) }
func TestBoundedSeqGen(t *testing.T)               { fuzzGen(t, &boundedSeqGen{}) }
func TestDiscMethodGen(t *testing.T)               { fuzzGen(t, &discMethodGen{}) }
func TestWasherMethodGen(t *testing.T)             { fuzzGen(t, &washerMethodGen{}) }
func TestShellMethodGen(t *testing.T)              { fuzzGen(t, &shellMethodGen{}) }
func TestConvergenceGen(t *testing.T)              { fuzzGen(t, &convergenceGen{}) }
func TestIrrationalIntegralGen(t *testing.T)       { fuzzGen(t, &irrationalIntegralGen{}) }
func TestStrategyGen(t *testing.T)                 { fuzzGen(t, &strategyGen{}) }
func TestReductionGen(t *testing.T)                { fuzzGen(t, &reductionGen{}) }

func TestFuzz(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range reg.Concepts() {
		gen, _ := reg.Get(id)
		t.Run(id, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				d := rand.Float64()
				p := gen.Generate(generator.GeneratorContext{Difficulty: d})
				if p.Question == "" || p.Answer == "" || p.Explanation == "" {
					t.Fatalf("empty field at difficulty=%.2f for %s: q=%q a=%q", d, id, p.Question, p.Answer)
				}
			}
		})
	}
}

// TestDiscShellWasherGenDiscriminate is the P2.1 quality bar (mirrors the
// P1 polynomial template): each new easy pool must discriminate (distinct
// answers) with production (typed-answer) questions, and every sampled
// answer form must grade against itself through the numeric router the
// new concepts declare.
func TestDiscShellWasherGenDiscriminate(t *testing.T) {
	rand.Seed(11)
	gens := map[string]generator.Generator{
		"calc.integral.disc":   &discMethodGen{},
		"calc.integral.washer": &washerMethodGen{},
		"calc.integral.shell":  &shellMethodGen{},
	}
	r := grader.NewRouter()
	for _, a := range []string{"12", "8", "2", "32/5", "1/7", "7/3", "2/15", "7/15", "1/6", "1/2", "16/5", "4/3", "6", "128", "81/2"} {
		if res := r.Grade(grader.GradingNumeric, a, a); !res.Correct {
			t.Errorf("answer form %q does not grade against itself under numeric", a)
		}
	}
	for id, gen := range gens {
		answers := map[string]bool{}
		typed := 0
		const n = 150
		for i := 0; i < n; i++ {
			p := gen.Generate(generator.GeneratorContext{Difficulty: 0.12})
			if p.Question == "" || p.Answer == "" || p.Explanation == "" {
				t.Fatalf("%s: empty field at sample %d: q=%q a=%q e=%q", id, i, p.Question, p.Answer, p.Explanation)
			}
			answers[strings.ToLower(strings.TrimSpace(p.Answer))] = true
			if !strings.Contains(p.Question, "(yes/no)") {
				typed++
			}
			if res := r.Grade(grader.GradingNumeric, p.Answer, p.Answer); !res.Correct {
				t.Errorf("%s: sampled answer %q fails numeric self-grade (q=%q)", id, p.Answer, p.Question)
			}
		}
		if len(answers) < 2 {
			t.Errorf("%s: easy pool non-discriminating: %d distinct answers over %d samples", id, len(answers), n)
		}
		if typed == 0 {
			t.Errorf("%s: easy pool has no production (typed-answer) questions: recognition-only", id)
		}
	}
}

func TestSeqConvergenceAnswersAreChoices(t *testing.T) {
	g := &seqConvergenceGen{}
	for i := 0; i < 100; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64(), Seed: rand.Int63()})
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) < 2 {
			t.Fatalf("no options to tap: %q", p.Question)
		}
		found := false
		for _, text := range opts {
			if text == p.Answer {
				found = true
			}
		}
		if !found {
			t.Fatalf("answer %q is not one of the options: %q", p.Answer, p.Question)
		}
		if p.Explanation == "" {
			t.Fatalf("no explanation for %q", p.Question)
		}
	}
}

func TestClosedExtrema_ReadOffAvoidance(t *testing.T) {
	g := &closedExtremaGen{}
	for i := 0; i < 500; i++ {
		p := g.Generate(generator.GeneratorContext{
			Difficulty: rand.Float64(),
			Seed:       int64(i*43 + 17),
		})
		ans := strings.TrimSpace(p.Answer)
		// Check that numeric answer does not appear verbatim in question
		pattern := `(^|\D)` + ans + `(\D|$)`
		if matched, _ := regexp.MatchString(pattern, p.Question); matched {
			t.Fatalf("draw %d: closed extrema question %q prints answer %q in stem", i, p.Question, ans)
		}
	}
}

func TestDiscontinuityChoicesCoverEveryKind(t *testing.T) {
	g := &discontinuityGen{}
	seen := map[string]bool{}
	for i := 0; i < 300; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		if !strings.Contains(p.Question, "\n\nA)") {
			t.Fatalf("discontinuity question has no option list: %q", p.Question)
		}
		options := strings.Split(p.Question, "\n\n")[1:]
		if len(options) != 4 {
			t.Fatalf("discontinuity question has %d options, want 4: %q", len(options), p.Question)
		}
		found := false
		for _, option := range options {
			if strings.TrimSpace(option[3:]) == p.Answer {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("correct answer %q is not among the options: %q", p.Answer, p.Question)
		}
		seen[p.Answer] = true
	}
	if len(seen) != 4 {
		t.Fatalf("300 draws produced %d discontinuity kinds, want 4: %v", len(seen), seen)
	}
}

// The grader strips the learner's +C only when the expected answer carries one,
// so an antiderivative published without it rejects a correct "2x^4 + C".
func TestIntegralPowerRulePublishesTheConstant(t *testing.T) {
	for range 50 {
		p := (&integralPowerRuleGen{}).Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		if !strings.HasSuffix(p.Answer, "+C") {
			t.Fatalf("answer %q has no +C\nquestion: %s", p.Answer, p.Question)
		}
		if strings.Contains(p.Question, "omit") {
			t.Fatalf("stem tells the learner to drop the constant: %s", p.Question)
		}
	}
}
