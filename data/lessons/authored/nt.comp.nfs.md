# The number field sieve

The number field sieve is the fastest known classical factorisation method for large numbers. It replaces the quadratic polynomial with a number field.

## The idea

Two polynomials with a common root modulo n produce pairs of smooth values in two different rings. The pairs combine into a congruence of squares.

## The complexity

The heuristic running time is exponential in the cube root of the logarithm times a power of the log log. The constant is the cube root of sixty-four ninths.

## The record

The method set the records for factoring RSA challenge numbers. Its subexponential growth is why RSA key sizes grew with computing power.

To check your understanding, choose two polynomials, state the exponent and name a record.

The number field sieve is the quadratic sieve lifted into a number field, and the lift buys a cube root in the exponent.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sub-exponential factoring)

The number field sieve factors $n$ in time $L_n\!\left[\tfrac13,\left(\tfrac{64}{9}\right)^{1/3}\right]=\exp\!\left(\left(\left(\tfrac{64}{9}\right)^{1/3}+o(1)\right)(\log n)^{1/3}(\log\log n)^{2/3}\right)$, better than the quadratic sieve's exponent $\tfrac12$.

## Proof

Both sieves look for many smooth relations and solve a parity system. The quadratic sieve draws values of size about $\sqrt n$; the number field sieve draws values of size about $n^{2/(3d)}$ inside a degree-$d$ number field, and the optimal $d$ grows like $(\log n/\log\log n)^{1/3}$. The smaller smoothness bound that follows converts into the $\tfrac13$ exponent by the standard saddle-point estimate for the number of $B$-smooth integers.

## Worked example

Estimate the two exponents for a $100$-digit $n$.

**Step 1.** Take $n=10^{200}$, so $\log n\approx 460.5$, $\log\log n\approx 6.13$, $(\log n)^{1/2}\approx 21.46$ and $(\log n)^{1/3}\approx 7.72$.

**Step 2.** Quadratic sieve exponent: $(\log n)^{1/2}(\log\log n)^{1/2}\approx 21.46\cdot 2.48\approx 53.2$.

**Step 3.** Number field sieve exponent: $\left(\tfrac{64}{9}\right)^{1/3}\approx 1.923$, so $1.923\cdot 7.72\cdot 3.35\approx 49.7$.

**Answer.** $49.7<53.2$, so the number field sieve is the faster method at this size.

**Check.** Both are $o(n^{\varepsilon})$ for every $\varepsilon>0$, and the gap widens as $n$ grows because $\tfrac13<\tfrac12$.

### Common mistake

Comparing the two only by the constant $1.923$ without the exponent class. The improvement is in the power of $\log n$, not in the constant alone.
