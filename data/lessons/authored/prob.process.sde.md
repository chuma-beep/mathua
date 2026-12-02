# Stochastic differential equations

Stochastic differential equations belongs to probability_theory.processes. This lesson separates the idea into three question families: drift and diffusion, Euler step and solution mean. Each section names the object, shows the computation and states how to check the result.

## Drift and diffusion

The first family asks for drift and diffusion. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Euler step

The second family asks for Euler step. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Solution mean

The third family asks for solution mean. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood stochastic differential equations, not just memorised a formula.

## Theorem (Existence and uniqueness for Lipschitz coefficients)

Let \(b\) and \(\sigma\) be globally Lipschitz in \(x\) with \(|b(t,x)-b(t,y)|+|\sigma(t,x)-\sigma(t,y)|\le L|x-y|\) and at most linear growth. Then the equation
\[
dX_t=b(t,X_t)\,dt+\sigma(t,X_t)\,dB_t,\qquad X_0=x_0
\]
has a unique strong solution, and that solution is adapted to the Brownian filtration.

## Proof

Picard iteration defines \(X^{(0)}_t=x_0\) and
\[
X^{(n+1)}_t=x_0+\int_0^t b(s,X^{(n)}_s)\,ds+\int_0^t \sigma(s,X^{(n)}_s)\,dB_s .
\]
For \(t\le T\), the Lipschitz bound and the Ito isometry give
\[
\mathbb{E}\sup_{s\le t}|X^{(n+1)}_s-X^{(n)}_s|^2
\le C\int_0^t \mathbb{E}\sup_{r\le s}|X^{(n)}_r-X^{(n-1)}_r|^2\,ds
\]
for a constant \(C\) that depends on \(L\) and \(T\). Iterating yields a bound \(C^n t^n/n!\), so the sequence is Cauchy in the sup norm on \([0,T]\). Completeness gives a limit \(X\), and passing to the limit in the integral equation shows that \(X\) solves it. If \(Y\) is another solution, Gronwall's inequality applied to \(\mathbb{E}\sup_{s\le t}|X_s-Y_s|^2\) gives zero, so the solution is unique.

## Worked example

Take geometric Brownian motion \(dX_t=0.1X_t\,dt+0.2X_t\,dB_t\) with \(X_0=1\). Guess \(X_t=\exp((0.1-0.02)t+0.2B_t)\). Ito's formula with \(f(t,x)=e^{at+cx}\), \(a=0.08\), \(c=0.2\), gives
\[
dX_t=X_t\big[(0.08+\tfrac12(0.2)^2)\,dt+0.2\,dB_t\big]=X_t(0.1\,dt+0.2\,dB_t),
\]
which matches the equation. At \(t=1\) with \(B_1=0.5\),
\[
X_1=e^{0.08+0.1}=e^{0.18}\approx 1.1972 .

**Answer.** \(X_t=\exp(0.08t+0.2B_t)\) and \(X_1\approx 1.1972\).

**Check.** The expectation under the law is \(\mathbb{E}[X_1]=e^{0.1}\approx 1.1052\), because the \(-\sigma^2/2\) term is exactly what the exponential martingale needs. The path value \(1.1972\) lies above the mean, which is allowed: the distribution is lognormal and skewed.

### Common mistake

Do not drop the \(-\tfrac12\sigma^2t\) correction when exponentiating a solution. Writing \(X_t=e^{0.1t+0.2B_t}\) gives drift \(0.12X_t\), not \(0.1X_t\), because Ito adds the second-order term.
