# Power-Series Solutions

**Power-series solution:** Assume $y = \sum a_n x^n$ (or a series about another point), substitute into the ODE, and match coefficients of each power. The result is a recurrence for the $a_n$, which determines the solution from its initial values.

## Coefficients from the recurrence

Differentiating the series shifts the index, so each term of the ODE becomes a series. Setting the coefficient of $x^n$ to zero for every $n$ gives the recurrence. For a first-order equation the recurrence is one step; for a second-order equation it links $a_{n+2}$ to earlier coefficients.

## Worked: exponential and cosine

1. For $y' = 2y$ with $y(0) = 1$, the solution is $e^{2x} = \sum (2x)^n/n!$, so $a_2 = 4/2 = 2$.
2. For $y'' + y = 0$ with $y(0)=1$ and $y'(0)=0$, the solution is $\cos x = 1 - x^2/2 + \cdots$, so $a_2 = -1/2$.
3. For $y'' - y = 0$ with the same data, the solution is $\cosh x = 1 + x^2/2 + \cdots$, so $a_2 = 1/2$.

## Radius and singular points

A power series solves the equation on an interval where the coefficient of $y''$ does not vanish and the other coefficients are analytic; a point where the leading coefficient vanishes is singular. At a regular singular point the Frobenius method allows a series with a fractional or shifted power. The radius of convergence is limited by the nearest singular point in the complex plane.

## Theorem (power-series solutions at an ordinary point)

If $P,Q,f$ are analytic at $x_0$, every solution of $y''+Py'+Qy=f$ is analytic at $x_0$, with a series $\sum a_n(x-x_0)^n$ whose coefficients satisfy a recurrence, and with radius at least the distance to the nearest singularity of $P,Q,f$ in the complex plane.

## Proof

Write $P=\sum p_n(x-x_0)^n$ and similarly for $Q,f$, and substitute $y=\sum a_n(x-x_0)^n$. The product of two convergent series is convergent in the smaller radius, so the coefficient of each power is a finite combination of earlier $a_n$ plus $a_{n+2}(n+2)(n+1)$; solving for $a_{n+2}$ gives the recurrence. Convergence follows from the growth estimate on the coefficients, and analyticity of the coefficients guarantees the radius claimed.

## Worked example

Solve $y''-xy=0$ near $0$ with $y(0)=1$, $y'(0)=0$ (Airy-type).

**Step 1.** $y=\sum a_nx^n$ gives $\sum (n+2)(n+1)a_{n+2}x^n=\sum a_nx^{n+1}$.

**Step 2.** Comparing coefficients: $2a_2=0$, $6a_3=a_0=1$, $12a_4=a_1=0$, $20a_5=a_2=0$.

**Step 3.** Hence $a_2=a_4=a_5=0$ and $y=1+\frac{x^3}{6}+\cdots$.

**Answer.** $y=1+\frac{x^3}{6}+O(x^6)$, the even-looking branch with $y'(0)=0$.

**Check.** $y''=x+O(x^4)$ and $xy=x+\frac{x^4}{6}+O(x^7)$: the cubic terms agree.

### Common mistake

Forgetting to shift the index so that both sides are powers of $x^n$. Comparing $x^n$ with $x^{n+1}$ directly loses one relation and the recurrence comes out wrong.
