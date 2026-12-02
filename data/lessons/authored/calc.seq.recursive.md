# Limits of recursive sequences

A recursive sequence is analysed by finding its fixed points and then proving the iteration approaches one. Monotonicity and boundedness usually supply the proof.

## Halving

If \(x_{n+1}=x_{n}/2\), every step halves the distance to zero. Starting from \(k\), the number of steps needed to drop below one is the number of halvings that fit into \(k\).

## Averaging

If \(x_{n+1}=(x_{n}+a)/2\), the limit solves \(x=(x+a)/2\). The fixed point is \(a\), so the sequence converges to the constant being averaged in.

## A linear map

If \(x_{n+1}=rx_{n}+c\) with \(|r|<1\), the limit is \(c/(1-r)\). For \(r=1/2\) the limit is \(2c\), twice the constant term.

To check your understanding, halve repeatedly, solve the fixed-point equation and solve for the limit.

Find the fixed point first, then prove the iteration reaches it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Convergent recursive sequences)

Let \(a_{n+1} = f(a_{n})\) with \(f\) continuous. If the sequence converges to \(L\), then \(L = f(L)\). If in addition \(|f'(x)| \le c < 1\) on an interval containing all terms, the sequence converges to the unique fixed point in that interval at a geometric rate.

## Proof

Suppose \(a_{n} \to L\). Continuity of \(f\) gives
\[
f(L) = f\!\left(\lim a_{n}\right) = \lim f(a_{n}) = \lim a_{n+1} = L,
\]
so \(L\) is a fixed point. For the rate, the mean value theorem gives \(a_{n+1} - L = f(a_{n}) - f(L) = f'(\xi_{n})(a_{n} - L)\), hence \(|a_{n+1} - L| \le c\,|a_{n} - L|\) and by induction \(|a_{n} - L| \le c^{\,n-1}|a_{1} - L|\). Since \(c < 1\), the bound tends to zero. A second fixed point in the interval would violate the same contraction estimate, so the limit is unique.

## Worked example

Let \(a_{1} = 1\) and
\[
a_{n+1} = \frac{1}{2}\left(a_{n} + \frac{2}{a_{n}}\right).
\]
If the sequence converges to \(L > 0\), then \(L = (L + 2/L)/2\), so \(2L = L + 2/L\), hence \(L^{2} = 2\) and \(L = \sqrt{2}\). Convergence follows because \(a_{n} \ge \sqrt{2}\) for \(n \ge 1\) by AM-GM, and
\[
a_{n+1} - a_{n} = \frac{2 - a_{n}^{2}}{2a_{n}} \le 0,
\]
so the sequence decreases and is bounded below. A decreasing sequence bounded below converges, and its limit must be \(\sqrt{2}\).

**Answer.** \(L = \sqrt{2} \approx 1.41421\).

**Check.** Starting from \(1\), the terms are \(1.5\), \(1.41667\), \(1.41422\), \(1.41421\), matching the limit to five decimals.

### Common mistake

A fixed point equation does not prove convergence. For \(a_{n+1} = 2a_{n}\) the only fixed point is \(0\), yet the sequence diverges from every nonzero start. One must first show the sequence converges, for example by monotonicity and a bound.
