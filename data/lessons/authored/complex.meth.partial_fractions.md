# Partial fractions

Distinct linear factors give constant numerators, and the coefficients are residues.

## Form

A proper rational function with distinct poles splits as \(\sum A_{k}/(z-c_{k})\) with constant numerators.

## Coefficients

Multiplying by \(z-c_{k}\) and setting \(z=c_{k}\) returns \(A_{k}\), the residue at that pole.

## Sum

The sum of the coefficients is the value the rational function would have at infinity, often zero.

To check your understanding, write the sum, isolate one coefficient and add the coefficients.

Partial fractions and residues are the same decomposition viewed twice.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (principal parts of a rational function)

Let $f = P/Q$ be rational with $\deg P < \deg Q$ and distinct poles $a_1,\dots,a_n$ of orders $m_k$. Then
$$f(z) = \sum_{k=1}^{n}\sum_{j=1}^{m_k}\frac{c_{k,-j}}{(z-a_k)^{j}},$$
where the coefficients are the negative-index Laurent coefficients. If $\deg P \ge \deg Q$ a polynomial part is added first by division.

## Proof

Let $S_k$ be the principal part at $a_k$, the finite sum of the negative-index terms. Then $f - \sum_k S_k$ has no poles anywhere in $\mathbb{C}$, so it is entire, and since every term decays at infinity (as $\deg P<\deg Q$) it tends to $0$. An entire function that is bounded and tends to zero is zero, so $f = \sum_k S_k$. For $\deg P \ge \deg Q$, polynomial division writes $f = p + P_1/Q$ with $\deg P_1 < \deg Q$ and the same argument applies to $P_1/Q$.

## Worked example

Decompose $f(z) = \dfrac{z^2+1}{z(z-1)}$.

**Step 1.** Degrees are equal, so divide: $z^2+1 = (z^2 - z) + (z + 1)$, giving $f = 1 + \dfrac{z+1}{z(z-1)}$.

**Step 2.** Residue at $0$: $\lim_{z\to0} z\,f(z) = \dfrac{0+1}{0-1} = -1$. Residue at $1$: $\lim_{z\to1}(z-1)f(z) = \dfrac{1+1}{1} = 2$.

**Step 3.** $f(z) = 1 - \dfrac{1}{z} + \dfrac{2}{z-1}$.

**Answer.** $1 - \dfrac1z + \dfrac{2}{z-1}$.

**Check.** Combine over $z(z-1)$: $\dfrac{z(z-1) - (z-1) + 2z}{z(z-1)} = \dfrac{z^2 - z - z + 1 + 2z}{z(z-1)} = \dfrac{z^2+1}{z(z-1)}$.

### Common mistake

Omitting the polynomial part when $\deg P \ge \deg Q$. Without the leading $1$, the terms $-1/z + 2/(z-1)$ tend to $0$ at infinity and cannot represent a function tending to $1$.
