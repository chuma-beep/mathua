# Orders of zeros and poles

The order of a zero or pole is the exponent of the first nonzero Laurent term.

## Zeros

A zero of order \(k\) contributes a factor \((z-c)^{k}\), so the first nonzero term has exponent \(k\).

## Products

Orders add under multiplication, because the exponents add.

## Quotients

Orders subtract under division, and a negative result records a pole.

To check your understanding, find the first term, add the orders and subtract the orders.

One integer records how fast a function vanishes or blows up.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (order as the first nonzero coefficient)

Let $f$ be analytic on a punctured neighbourhood of $a$ with Laurent expansion $f(z) = \sum_{n\ge -m} c_n(z-a)^n$, $c_{-m}\ne 0$.

1. $a$ is a zero of order $m \ge 1$ exactly when $f(z) = (z-a)^m g(z)$ with $g$ analytic and $g(a) \ne 0$.
2. $a$ is a pole of order $m \ge 1$ exactly when $c_{-m}\ne 0$ and $c_n = 0$ for $n < -m$.

## Proof

For (1), the Taylor expansion $f(z) = \sum_{n\ge0} a_n (z-a)^n$ has first nonzero coefficient $a_m$, so $f(z) = (z-a)^m g(z)$ with $g(z) = \sum_{n\ge m} a_n (z-a)^{n-m}$ and $g(a) = a_m \ne 0$. Conversely such a factorisation forces the first $m$ Taylor coefficients to vanish and the $m$-th to equal $g(a)$. For (2) apply (1) to $1/f$, whose zero order equals the pole order of $f$.

## Worked example

Classify the singularity of $f(z) = \dfrac{\sin z}{z^3}$ at $0$ and find its residue.

**Step 1.** $\sin z = z - \dfrac{z^3}{6} + \dfrac{z^5}{120} - \cdots$.

**Step 2.** Divide by $z^3$: $f(z) = z^{-2} - \dfrac16 + \dfrac{z^2}{120} - \cdots$.

**Step 3.** The most negative power is $z^{-2}$, so the pole has order $2$.

**Step 4.** The coefficient of $z^{-1}$ is absent, so the residue is $0$.

**Answer.** Pole of order $2$, residue $0$.

**Check.** $z^2 f(z) = \sin z / z \to 1 \ne 0$, confirming order exactly $2$; $zf(z) = \sin z/z^2 \to \infty$, confirming it is not order $1$.

### Common mistake

Counting the number of displayed terms instead of locating the first nonzero coefficient. In $\dfrac{(z-1)^2}{(z-1)^2}$ the singularity is removable: order $0$, not $2$.
