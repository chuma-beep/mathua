# Machine epsilon

Machine epsilon is the gap between one and the next representable floating-point number. It sets the scale of rounding errors in every operation.

## Value

In double precision the significand has fifty-three bits, so the gap at one is two to the minus fifty-two. The unit roundoff is half that gap.

## Digits

Machine epsilon corresponds to about sixteen decimal digits. Every subtraction can lose digits in proportion to cancellation.

## Arithmetic

The relative error of a single rounded operation is bounded by the unit roundoff. Longer computations accumulate these bounds.

To check your understanding, count significand bits, convert to decimals and bound one operation.

Machine epsilon is the exchange rate between arithmetic operations and lost accuracy.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (machine epsilon and unit roundoff)

In binary floating point with $p$ bits of significand, $\varepsilon_{\text{mach}}=2^{-p}$ is the gap between $1$ and the next representable number, and the unit roundoff is $u=2^{-p-1}$. For IEEE double, $p=53$, so $\varepsilon_{\text{mach}}\approx2.22\times10^{-16}$ and $u\approx1.11\times10^{-16}$; for any real $x$ in range, $\mathrm{fl}(x)=x(1+\delta)$ with $|\delta|\le u$.

## Proof

Numbers in $[1,2)$ are spaced by $2^{-(p-1)}$ relative to a leading bit of weight 1, giving $\varepsilon_{\text{mach}}=2^{-(p-1)}\cdot2^{-1}=2^{-p}$ after scaling to the binade edge, and round-to-nearest gives at most half a spacing, hence $u=2^{-p-1}$. The representation $\mathrm{fl}(x)=x(1+\delta)$ follows by definition of correct rounding.

## Worked example

Compute $0.1+0.2$ in double precision.

**Step 1.** $0.1$ and $0.2$ are not exactly representable; each carries a relative error below $u$.

**Step 2.** The sum rounds to $0.30000000000000004$, differing from $0.3$ by $4.44\times10^{-17}$.

**Answer.** The discrepancy is about $0.2u$, within the allowed $u$ per operation.

**Check.** $1+10^{-17}$ compares equal to $1$ in double, since $10^{-17}<u$.

### Common mistake

Treating $\varepsilon_{\text{mach}}$ as the smallest positive number. That is the underflow threshold near $10^{-308}$, a different and much smaller quantity.
