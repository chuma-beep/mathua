# The gamma function at half-integers

The gamma function extends the factorial, and at half-integers its values carry sqrt(pi) times a rational number.

## Factorials

\(\Gamma(n+1)=n!\) for every nonnegative integer \(n\), so gamma interpolates the factorial.

## Half-integers

\(\Gamma(1/2)=\sqrt{\pi}\), and the recursion produces \(\Gamma(n+1/2)=\frac{(2n)!}{4^{n}n!}\sqrt{\pi}\).

## Duplication

The duplication formula relates \(\Gamma(z)\Gamma(z+1/2)\) to \(\Gamma(2z)\), which pins the half-integer constants.

To check your understanding, evaluate at an integer, use the half-integer formula and apply duplication.

Gamma is the factorial with a square root of pi at the half-integers.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem ($\Gamma(1/2) = \sqrt{\pi}$)

$$\Gamma\!\left(\tfrac12\right) = \int_0^\infty t^{-1/2}e^{-t}\,dt = \sqrt{\pi}.$$

## Proof

Substitute $t = x^2$, $dt = 2x\,dx$: the integral becomes $2\int_0^\infty e^{-x^2}dx$. Squaring,
$$\left(\int_0^\infty e^{-x^2}dx\right)^2 = \int_0^\infty\!\!\int_0^\infty e^{-(x^2+y^2)}dx\,dy = \int_0^{\pi/2}\!\!\int_0^\infty e^{-r^2}r\,dr\,d\theta = \frac{\pi}{2}\cdot\frac12,$$
by polar coordinates. Hence the single integral is $\sqrt\pi/2$ and $\Gamma(1/2) = 2\cdot\sqrt\pi/2 = \sqrt\pi$.

## Worked example

Use the functional equation and $\Gamma(1/2)$ to compute $\Gamma(7/2)$.

**Step 1.** $\Gamma(7/2) = \tfrac52\cdot\tfrac32\cdot\tfrac12\cdot\Gamma(1/2)$.

**Step 2.** The product of the fractions is $\dfrac{15}{8}$.

**Step 3.** So $\Gamma(7/2) = \dfrac{15\sqrt\pi}{8} \approx 3.3234$.

**Answer.** $\dfrac{15\sqrt\pi}{8}$.

**Check.** $\Gamma(3.5) \approx 3.32335$ numerically, matching to five decimals.

### Common mistake

Writing $\Gamma(1/2) = 1/2$ by analogy with factorials. The Gamma function interpolates the factorial, but $\Gamma(1/2)$ is $\sqrt\pi$, not $(1/2)!$ in the arithmetic sense.
