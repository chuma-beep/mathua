# Sums of roots of unity

The n-th roots of unity sum to zero, and so does any power sum whose exponent is not a multiple of n.

## The roots

The roots are \(\zeta^{k}\) for \(\zeta=e^{2\pi i/n}\) and \(k=0,\ldots,n-1\), and they form a regular polygon.

## Power sums

\(\sum_{k=0}^{n-1}\zeta^{kj}\) equals \(n\) when \(n\) divides \(j\) and zero otherwise.

## Geometric proof

The sum is a finite geometric series with ratio \(\zeta^{j}\), and the ratio is not one unless \(n\) divides \(j\).

To check your understanding, list the roots, test divisibility and form the ratio.

Roots of unity cancel in complete sets, and only multiples of the order survive.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sums over the roots of unity)

Let $\zeta = e^{2\pi i/n}$ and let $1,\zeta,\dots,\zeta^{n-1}$ be the $n$-th roots of unity. Then
<!-- verify: needs zeta = e^{2*pi*i/n} primitive n-th root of unity hypothesis -->
$$\sum_{k=0}^{n-1}\zeta^{k} = 0 \quad (n \ge 2), \qquad \prod_{k=0}^{n-1}\zeta^k = (-1)^{n+1}.$$

## Proof

The roots are the zeros of $z^n - 1$. By Vieta the sum of the roots is minus the coefficient of $z^{n-1}$, which is 0 for $n \ge 2$, and the product is $(-1)^n\cdot(-1) = (-1)^{n+1}$. Alternatively, the sum is a geometric series with ratio $\zeta \ne 1$: $\frac{\zeta^n - 1}{\zeta - 1} = 0$.

## Worked example

Show that $1 + \zeta + \zeta^2 + \zeta^3 + \zeta^4 = 0$ for $\zeta = e^{2\pi i/5}$ and use it to compute $\cos(72^\circ)$.

**Step 1.** Pair conjugate terms: $\zeta + \zeta^4 = 2\cos(72^\circ)$ and $\zeta^2+\zeta^3 = 2\cos(144^\circ)$.

**Step 2.** The sum is $1 + 2\cos 72^\circ + 2\cos 144^\circ = 0$. Since $\cos 144^\circ = 2\cos^2 72^\circ - 1$, this reads $4c^2 + 2c - 1 = 0$ with $c = \cos 72^\circ$.

**Step 3.** $c = \dfrac{-2 + \sqrt{4 + 16}}{8} = \dfrac{\sqrt5 - 1}{4} \approx 0.3090$.

**Answer.** $\cos 72^\circ = \dfrac{\sqrt5-1}{4}$.

**Check.** $\zeta + \zeta^4 = 2 \cdot 0.3090 = 0.6180 = 1/\varphi$, and $1 + 2(0.3090) + 2(-0.8090) = 1 + 0.618 - 1.618 = 0$.

### Common mistake

Assuming the sum vanishes for $n = 1$. There the single root is 1 and the sum is 1; the geometric-series proof divides by $\zeta - 1$, which is zero exactly in that case.
