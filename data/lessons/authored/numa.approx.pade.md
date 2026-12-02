# Padé approximants

A Padé approximant matches a function and its derivatives at one point using a ratio of polynomials. It often approximates better than a truncated Taylor series.

## Matching the Taylor series

A \([m/n]\) Padé approximant matches the Taylor series through degree \(m+n\). The numerator has degree \(m\) and the denominator degree \(n\).

The free coefficients number \(m+n+1\) after normalization. The matching conditions determine them.

Normalizing the denominator constant to 1 removes one redundant degree of freedom.

## The 1/1 approximant of the exponential

For \(e^x\), the \([1/1]\) approximant is \((1+x/2)/(1-x/2)\). It matches the series through the \(x^2\) term.

Unlike a truncated series, it can capture a pole-like behavior and may remain accurate farther from the expansion point.

The approximant is not the exponential. It agrees with it only near the expansion point.

## Evaluating the approximant

Substitute the value of \(x\) into numerator and denominator. The result is a rational number, not a polynomial term.

The denominator must not be zero at the evaluation point. A nearby zero limits the useful range of the approximation.

Rational functions can model poles that polynomials cannot, which is the main reason to use a Padé approximant.

## Theorem (Pade approximants match the Taylor series to higher order)

The $[m/n]$ Pade approximant $P_m(x)/Q_n(x)$ with $Q_n(0)=1$ is the unique rational function whose Taylor expansion agrees with $f$ through order $m+n$; the coefficients solve a linear system of size $n$.

## Proof

Write $f(x)Q_n(x)-P_m(x)=O(x^{m+n+1})$. Comparing the coefficients of $x^{m+1},\dots,x^{m+n}$ gives $n$ linear equations for the $n$ unknowns of $Q_n$, with a Hankel matrix built from the Taylor coefficients; when that matrix is nonsingular the solution is unique, and then $P_m$ is determined by the first $m$ coefficients. A rational function with $m+n+1$ free parameters is exactly pinned by $m+n+1$ series coefficients.

## Worked example

**Step 1.** $f(x)=e^x=1+x+x^2/2+x^3/6+\cdots$; take $[1/1]$.
**Step 2.** $(1+q_1x)(1+x+x^2/2+\cdots)=1+p_0+p_1x+O(x^3)$; the $x^2$ coefficient gives $q_1+1/2=0$, so $q_1=-1/2$.
**Step 3.** Then $p_0=1$ and $p_1=1+q_1=1/2$, giving $(1+x/2)/(1-x/2)$.

**Answer.** $[1/1]=(1+x/2)/(1-x/2)$, which matches $e^x$ through $x^2$.

**Check.** At $x=0.1$: the approximant gives $1.05/0.95=1.105263$ and $e^{0.1}=1.105171$, an error of $9\times10^{-5}$ against $5\times10^{-3}$ for the linear Taylor polynomial.

### Common mistake

choosing the denominator degree larger than the number of available series coefficients, which leaves the system underdetermined.
