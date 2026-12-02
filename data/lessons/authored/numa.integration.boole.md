# Boole’s rule

Boole’s rule integrates over four subintervals using five function values and a fixed set of weights.

## The five-point weights

Boole’s rule uses the weights 7, 32, 12, 32 and 7. The weighted sum is \(7f_0+32f_1+12f_2+32f_3+7f_4\).

The weights sum to 90. The symmetry around the middle value is part of the rule.

The pattern is not the same as Simpson’s rule, which uses three points.

## The integral estimate

With step \(h\), the estimate is \((2h/45)\) times the weighted sum. The factor 2/45 comes from integrating the interpolating quartic.

When \(h=45\), the factor is 2, which makes hand calculations easy. The rule is exact for polynomials up to degree 5.

The rule is not exact for a general degree-6 polynomial, so the error is of order \(h^6\).

## Composite Boole

A composite rule applies Boole’s rule to panels of four subintervals. Adjacent panels share endpoints.

For \(m\) panels, the number of distinct function values is \(4m+1\). Reusing shared endpoints avoids extra evaluations.

The composite error is the sum of the panel errors, which is why smooth panels are preferred.

## Theorem (Boole's rule integrates quintics exactly)

For five equally spaced points with $h=(b-a)/4$,
$$\int_a^bf\approx\frac{2h}{45}\bigl(7f_0+32f_1+12f_2+32f_3+7f_4\bigr),$$
with error $-\frac{8h^7}{945}f^{(6)}(\xi)$.

## Proof

The weights are those of the exact integral of the quartic interpolant through the five points: integrating the Lagrange basis over $[0,4h]$ gives $14h/45$, $64h/45$, $24h/45$, $64h/45$, $14h/45$, which is $\frac{2h}{45}(7,32,12,32,7)$. The rule is exact for polynomials of degree at most 5, one more than the interpolant's degree, by symmetry, and the first failing term gives the stated error.

## Worked example

**Step 1.** Approximate $\int_0^1e^x\,dx$ with $h=0.25$ and five points.
**Step 2.** The weighted sum is $7+32(1.28403)+12(1.64872)+32(2.11700)+7(2.71828)$, giving $154.6456$.
**Step 3.** Multiply by $2h/45=0.011111$: $1.71828$.

**Answer.** $1.71828$ to six digits, error below $10^{-6}$.

**Check.** With five points Simpson needed three intervals and erred by $5.8\times10^{-4}$; Boole's extra two orders show as roughly a thousandfold reduction.

### Common mistake

using Simpson weights with five points, which silently halves the accuracy and breaks the exactness on quartics.
