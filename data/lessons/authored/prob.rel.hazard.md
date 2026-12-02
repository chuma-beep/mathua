# The hazard rate

The hazard rate is the instantaneous failure rate conditional on survival to the current time. It describes ageing directly.

## Definition

The hazard is the density divided by the survival function, \(h(t)=f(t)/S(t)\).

## From survival

The survival function is the exponential of the negative cumulative hazard, so the hazard determines the lifetime law.

## Shapes

A decreasing hazard describes infant mortality, a constant hazard describes memorylessness and an increasing hazard describes wear-out.

To check your understanding, take the density, integrate the hazard and name a decreasing case.

The hazard rate is failure risk per unit time among survivors.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (survival from the cumulative hazard)

Let a nonnegative lifetime \(T\) have density \(f\), survival \(S(t)=P(T>t)\) and hazard
\[
h(t)=\frac{f(t)}{S(t)},\qquad S(t)>0.
\]
Then
\[
S(t)=\exp\left(-\int_0^{t}h(u)\,du\right)
=\exp\left(-H(t)\right),
\]
where \(H(t)=\int_0^{t}h(u)\,du\) is the cumulative hazard.

## Proof

Since \(f=-S^{\prime}\) on intervals where \(S\) is differentiable,
\[
h(t)=\frac{f(t)}{S(t)}=-\frac{S^{\prime}(t)}{S(t)}
=-\frac{d}{dt}\log S(t).
\]
Integrating from \(0\) to \(t\),
\[
\log S(t)-\log S(0)=-\int_0^{t}h(u)\,du.
\]
The survival function satisfies \(S(0)=1\), so \(\log S(0)=0\) and
\[
S(t)=\exp\left(-\int_0^{t}h(u)\,du\right).
\]
The hazard therefore determines the lifetime law, because it determines \(S\) and hence the distribution.

## Worked example

A lifetime has hazard \(h(t)=2t\) for \(t\ge0\). Find the survival function, the density and the median lifetime.

The cumulative hazard is
\[
H(t)=\int_0^{t}2u\,du=t^{2},
\]
so
\[
S(t)=e^{-t^{2}},\qquad f(t)=-S^{\prime}(t)=2t\,e^{-t^{2}}.
\]
The median solves \(S(t)=1/2\):
\[
e^{-t^{2}}=\tfrac12
\quad\Longrightarrow\quad
t^{2}=\ln2
\quad\Longrightarrow\quad
t=\sqrt{\ln2}\approx0.8326.
\]

**Answer.** \(S(t)=e^{-t^{2}}\), \(f(t)=2t e^{-t^{2}}\), median \(\sqrt{\ln2}\approx0.8326\).

**Check.** The density integrates to one: \(\int_0^\infty2t e^{-t^{2}}dt=\left[-e^{-t^{2}}\right]_0^\infty=1\). At \(t=0\) the survival is \(1\), and \(S\) decreases because \(h>0\). The hazard at \(t=1\) is \(2\), consistent with \(f(1)/S(1)=2e^{-1}/e^{-1}=2\).

### Common mistake

The hazard rate is not a probability and need not lie below one. It has units of inverse time, and here \(h(1)=2\) per unit time. Only quantities such as \(h(t)\,dt\) for a small interval, or a probability computed from \(S\), are bounded by one.
