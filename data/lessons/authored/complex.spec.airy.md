# Airy functions

Airy functions solve y''=xy and describe turning points, with a fixed Wronskian.

## Equation

The Airy equation \(y''=xy\) has two independent solutions, \(\operatorname{Ai}\) and \(\operatorname{Bi}\).

## Two solutions

Because the equation is second order, its solution space has dimension two and every solution is a combination of the pair.

## Wronskian

The Wronskian of \(\operatorname{Ai}\) and \(\operatorname{Bi}\) is a nonzero constant, so the two solutions are independent everywhere.

To check your understanding, read the order, count the basis and compute the Wronskian.

The Airy equation is the simplest model of a turning point.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Airy function solves $y'' = zy$)

$\operatorname{Ai}(z) = \dfrac{1}{\pi}\int_0^\infty \cos\!\left(\tfrac{t^3}{3} + zt\right)dt$ is entire and satisfies $\operatorname{Ai}''(z) = z\,\operatorname{Ai}(z)$, with the asymptotic behaviour $\operatorname{Ai}(x) \sim \dfrac{1}{2\sqrt\pi}x^{-1/4}e^{-\frac23 x^{3/2}}$ for $x \to +\infty$.

## Proof

Differentiate under the integral sign twice in $z$: $\operatorname{Ai}''(z) = -\frac1\pi\int_0^\infty t^2\cos(\frac{t^3}{3}+zt)dt$. Integrate $\int_0^\infty t^2\cos(\frac{t^3}{3}+zt)dt$ by parts with $u = \cos(\frac{t^3}{3}+zt)$, using $\partial_t\sin(\frac{t^3}{3}+zt) = (t^2+z)\cos(\frac{t^3}{3}+zt)$; the boundary term vanishes at both ends for $\operatorname{Im}z$ bounded, leaving $-z\int_0^\infty\cos(\frac{t^3}{3}+zt)dt$. Hence $\operatorname{Ai}'' = z\operatorname{Ai}$. The asymptotic formula comes from the saddle point at $t = i\sqrt{x}$.

## Worked example

Find the power series of $\operatorname{Ai}$ about $0$ up to $z^3$ and locate the first zero numerically.

**Step 1.** Write $\operatorname{Ai}(z) = \sum a_n z^n$; the equation gives $(n+2)(n+1)a_{n+2} = a_{n-1}$ with $a_{-1}=0$.

**Step 2.** From $a_0 = \operatorname{Ai}(0) = \frac{1}{3^{2/3}\Gamma(2/3)} \approx 0.35503$ and $a_1 = -\operatorname{Ai}'(0) \approx -0.25882$: $a_2 = 0$, $a_3 = a_0/6 \approx 0.05917$.

**Step 3.** $\operatorname{Ai}(z) \approx 0.35503 - 0.25882z + 0.05917z^3$; solving numerically gives the first zero at $z \approx 2.33811$.

**Answer.** $\operatorname{Ai}(z) = 0.35503 - 0.25882z + 0.05917z^3 + O(z^4)$, first zero $2.3381$.

**Check.** $\operatorname{Ai}(2.3381)$ from a numerical solver is $\approx 0$ and $\operatorname{Ai}'' = z\operatorname{Ai} \approx 0$ there, consistent with an inflection at the zero.

### Common mistake

Expecting $\operatorname{Ai}$ to decay for negative arguments. For $x \to -\infty$ it oscillates with slowly growing amplitude, $\operatorname{Ai}(x) \sim \pi^{-1/2}|x|^{-1/4}\sin(\frac23|x|^{3/2} + \frac\pi4)$, which is why the zeros accumulate on the negative axis.
