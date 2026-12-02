# The tangent triple-angle formula

The tangent triple-angle formula writes \(\tan 3x\) in terms of \(t = \tan x\) alone, as \((3t - t^{3})/(1 - 3t^{2})\).

## The triple-angle formula

The formula comes from adding \(2x\) and \(x\). A good test is an angle whose triple is already
known. At 45 degrees the tangent is 1. The formula gives -1, which is the tangent of 135. At 63.4
degrees the tangent is 2; the formula gives 2/11, about 0.1818, which is the tangent of 190.3
degrees. The denominator vanishes at 30 degrees, where the triple is 90 and the tangent is
infinite, so the formula reports that case correctly.

## The reciprocal tangent case

For cotangent, invert the formula and substitute \(c = \cot x\). The result is
\(\cot 3x = (c^{3} - 3c)/(3c^{2} - 1)\). At 45 degrees the cotangent is 1; the formula gives -1,
matching the cotangent of 135. At an angle whose cotangent is 2, near 26.6 degrees, the formula
gives 2/11, about 0.1818; the cotangent of 79.7 degrees agrees.

## Signs and reductions

The formula has period 60 degrees in \(x\), because the triple angle has period 180. At 15 degrees
the tangent is 0.2679; the formula gives about 1, which is the tangent of 45. A negative tangent
gives a negative result, so quadrant information passes through without extra cases. That is why
this formula needs no case analysis, unlike the sine and cosine triple-angle forms.

Check the denominator before trusting the formula.

## Theorem (Tangent of a triple angle)

$\tan 3\theta = \frac{3\tan\theta - \tan^3\theta}{1 - 3\tan^2\theta}$ wherever the denominator is nonzero.

## Proof

Apply the addition formula to $2\theta + \theta$ and then the double-angle formula for tangent. Collecting terms over the common denominator gives the stated rational expression; the excluded values are those where $\tan 3\theta$ has a pole or a factor vanishes.

## Worked example

Compute $\tan 3\theta$ for $\tan\theta = 1/2$.

**Step 1.** The numerator is $3/2 - 1/8 = 11/8$.

**Step 2.** The denominator is $1 - 3/4 = 1/4$.

**Step 3.** The quotient is $11/2$.

**Answer.** $\tan 3\theta = 11/2$.

**Check.** With $\theta \approx 26.57^\circ$, $3\theta \approx 79.7^\circ$ and $\tan 79.7^\circ \approx 5.5$, matching.

### Counterexample

A zero denominator signals an excluded angle, not an infinite tangent value to be trusted. At $\tan\theta = 1/\sqrt3$ the denominator $1 - 3\tan^2\theta$ vanishes, corresponding to $3\theta = \pi/2$ where the tangent does not exist. Returning a spurious value would place a finite slope where the graph has a vertical asymptote.
