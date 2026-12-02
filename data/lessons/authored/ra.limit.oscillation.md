# Oscillation

The oscillation of a function measures how much it moves near a point. It turns the qualitative idea of a jump into a number.

## Oscillation at a point

On an interval \(I\) around \(x\), the oscillation is the supremum of \(f\) on \(I\) minus its infimum there. The oscillation at \(x\) is the limit of these numbers as the interval shrinks to \(x\). For \(f(t) = \sin(1/t)\) near 0 every interval meets both 1 and -1, so the oscillation is 2.

## Discontinuities as oscillation

A function is continuous at \(x\) exactly when its oscillation there is zero. For \(f(t) = t\sin(1/t)\) the values shrink with \(t\), so the oscillation at 0 is 0 once \(f(0) = 0\) is set. A jump of size 1 gives oscillation 1, and the oscillation is therefore the size of the discontinuity.

## Oscillation and integrability

A bounded function on \([a,b]\) is Riemann integrable exactly when its set of discontinuities has measure zero. The oscillation bounds the gap between the upper and lower sums on each small interval, so the points where it stays positive are exactly the obstruction. The indicator of the rationals has oscillation 1 everywhere and is not integrable.

Oscillation assigns a magnitude to each failure of continuity, and the total of those magnitudes decides integrability.

## Theorem (Continuity via vanishing oscillation)

For $f : X \to \mathbb{R}$ and $a \in X$, define $\omega_f(a) = \inf_{\delta > 0}\ \sup\{|f(x) - f(y)| : x, y \in B(a,\delta)\}$. Then $f$ is continuous at $a$ if and only if $\omega_f(a) = 0$.

## Proof

If $f$ is continuous at $a$, given $\varepsilon > 0$ choose $\delta$ with $|f(x) - f(a)| < \varepsilon/2$ near $a$; then any two such values differ by less than $\varepsilon$, so the inner supremum is at most $\varepsilon$ and the infimum over $\delta$ is $0$. Conversely if $\omega_f(a) = 0$, for $\varepsilon > 0$ some $\delta$ has $\sup\{|f(x) - f(y)|\} < \varepsilon$ over $B(a,\delta)$, so $|f(x) - f(a)| < \varepsilon$ there, which is continuity.

## Worked example

Compute the oscillation of $f(x) = x^2$ at $a = 1$.

**Step 1.** On $B(1, \delta)$ the values range over $((1-\delta)^2, (1+\delta)^2)$.

**Step 2.** The spread is $(1+\delta)^2 - (1-\delta)^2 = 4\delta$.

**Step 3.** The infimum over $\delta > 0$ of $4\delta$ is $0$.

**Answer.** $\omega_f(1) = 0$, so $f$ is continuous at $1$.

**Check.** The spread $4\delta$ tends to zero with $\delta$, matching the continuity of the squaring map and its derivative $2$ at $1$.

### Counterexample

Positive oscillation detects discontinuity even when one-sided limits exist. For the step function $f = 0$ below $0$ and $1$ at and above $0$, every ball about $0$ contains values $0$ and $1$, so the inner supremum is $1$ for every $\delta$ and $\omega_f(0) = 1$. The jump is quantified exactly by the oscillation.
