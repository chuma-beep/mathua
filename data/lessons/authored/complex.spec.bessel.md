# Bessel functions of complex order

Bessel functions solve Bessel's equation and have simple values at the origin.

## At zero

\(J_{0}(0)=1\) and \(J_{n}(0)=0\) for every nonzero integer \(n\).

## Parity

\(J_{-n}(z)=(-1)^{n}J_{n}(z)\), so negative orders differ only by a sign.

## Series

The leading term of \(J_{n}\) is \(z^{n}/(2^{n}n!)\), which fixes the behaviour near the origin.

To check your understanding, evaluate order zero, apply the sign rule and read the leading power.

Bessel functions are the cylindrical analogue of sines and cosines.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Bessel's equation and the generating series)

The function $J_\nu(z) = \sum_{n\ge0}\frac{(-1)^n}{n!\,\Gamma(n+\nu+1)}\left(\frac z2\right)^{2n+\nu}$ is entire for integer $\nu \ge 0$ and satisfies Bessel's equation
$$z^2 J'' + z J' + (z^2 - \nu^2)J = 0 .$$

## Proof

For integer $\nu$ the coefficients are $c_n = \frac{(-1)^n}{n!\,(n+\nu)!\,2^{2n+\nu}}$, nonzero for all $n$, so the radius is infinite. Substituting the series into the differential equation, the coefficient of $z^{2n+\nu}$ is
$$c_n\big[(2n+\nu)^2 - \nu^2\big] + c_{n-1} = c_n\cdot 4n(n+\nu) + c_{n-1},$$
and $c_{n-1} = -4n(n+\nu)c_n$ by the definition of $c_n$, so every coefficient vanishes.

## Worked example

Compute $J_0(1)$ from the series to four decimals.

**Step 1.** $J_0(z) = 1 - \dfrac{z^2}{4} + \dfrac{z^4}{64} - \dfrac{z^6}{2304} + \cdots$

**Step 2.** At $z=1$: $1 - 0.25 + 0.015625 - 0.000434 + 0.000006 = 0.765197$.

**Step 3.** The next term is below $10^{-7}$.

**Answer.** $J_0(1) \approx 0.7652$.

**Check.** The known value is $0.7651976866$, and the differential equation at $z=1$ is consistent with $J_0''(1) = -J_0(1) - J_0'(1) \approx -0.7652 + 0.4401 = -0.3251$.

### Common mistake

Assuming $J_\nu$ is a polynomial for integer $\nu$. It is an infinite series with infinitely many real zeros; only the generating function expansion in powers of a parameter truncates.
