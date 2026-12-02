# The polygamma function

The polygamma functions are derivatives of the digamma function, and their differences give harmonic numbers.

## Digamma

\(\psi(z)=\Gamma'(z)/\Gamma(z)\), and \(\psi(1)=-\gamma\).

## Harmonic numbers

\(\psi(n+1)-\psi(1)=H_{n}\), the \(n\)-th harmonic number.

## Poles

Every polygamma function has a pole of order one at each nonpositive integer.

To check your understanding, differentiate the log gamma, take the difference and locate a pole.

Polygamma functions differentiate the logarithm of gamma.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (polygamma functions)

For $m \ge 0$ set $\psi^{(m)}(z) = \dfrac{d^{m+1}}{dz^{m+1}}\ln\Gamma(z)$. Then
$$\psi^{(m)}(z) = (-1)^{m+1}m!\sum_{k\ge0}\frac{1}{(z+k)^{m+1}} \quad (m \ge 1),$$
and in particular $\psi^{(1)}(1) = \zeta(2) = \pi^2/6$.

## Proof

From the Weierstrass product $\Gamma(z) = \frac{e^{-\gamma z}}{z}\prod_{k\ge1}\frac{e^{z/k}}{1+z/k}$ take logarithms: $\ln\Gamma(z) = -\gamma z - \ln z + \sum_{k\ge1}\left(\frac zk - \ln(1 + z/k)\right)$. Differentiating $m+1$ times, the first two terms contribute $-1/z$ once and then $(-1)^{m+1}m!/z^{m+1}$, while each summand $\frac zk - \ln(1+z/k)$ has $(m+1)$-st derivative $(-1)^{m+1}m!/(z+k)^{m+1}$. Summing gives the formula, and at $z=1$ it is $m!\sum_{k\ge0}(k+1)^{-(m+1)} = m!\,\zeta(m+1)$.

## Worked example

Compute $\psi^{(1)}(1)$ and $\psi^{(2)}(1)$.

**Step 1.** $m=1$: $\psi^{(1)}(1) = 1!\sum_{k\ge0}\frac{1}{(1+k)^2} = \zeta(2) = \pi^2/6 \approx 1.6449$.

**Step 2.** $m=2$: $\psi^{(2)}(1) = -2!\sum_{k\ge0}\frac{1}{(1+k)^3} = -2\zeta(3) \approx -2.4041$.

**Step 3.** The signs alternate with $m$, as the formula's $(-1)^{m+1}$ requires.

**Answer.** $\pi^2/6$ and $-2\zeta(3)$.

**Check.** $\psi^{(1)}(z)$ is positive and decreasing, and $\psi^{(1)}(1) = 1.6449 > \psi^{(1)}(2) = \zeta(2) - 1 = 0.6449$, consistent with the series.

### Common mistake

Dropping the $m!$ factor. For $m=2$ the coefficient is $2$, not $1$; without it the value at $1$ would be $-\zeta(3)$, half the correct magnitude.
