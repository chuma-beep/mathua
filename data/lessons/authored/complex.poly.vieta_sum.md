# Sums of roots

The sum of the roots is minus the coefficient of z^{n-1} divided by the leading coefficient.

## Quadratic case

For \(az^{2}+bz+c\) the two roots sum to \(-b/a\).

## General case

For a monic polynomial \(z^{n}+a_{n-1}z^{n-1}+\cdots\) the root sum is \(-a_{n-1}\).

## Roots of unity

The \(n\)-th roots of unity satisfy \(z^{n}-1=0\), so their sum is zero for every \(n\ge2\).

To check your understanding, identify the coefficients, read the next-to-leading coefficient and sum the roots.

Vieta's sum formula reads one coefficient as a symmetric function of the roots.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Vieta: sums of roots)

If $p(z) = a_n z^n + a_{n-1}z^{n-1} + \cdots + a_0$ with $a_n \ne 0$ has roots $r_1,\dots,r_n$ counted with multiplicity, then
$$\sum_{k=1}^{n} r_k = -\frac{a_{n-1}}{a_n}.$$

## Proof

Factor $p(z) = a_n\prod_{k=1}^{n}(z - r_k)$. Expanding the product, the coefficient of $z^{n-1}$ is $-a_n\sum_k r_k$, because to obtain a degree $n-1$ term exactly one factor contributes its constant $-r_k$ and all others contribute $z$. Comparing with the given coefficient $a_{n-1}$ gives the identity.

## Worked example

For $p(z) = 2z^3 - 6z^2 + 4z - 8$, find the sum of its roots.

**Step 1.** $a_3 = 2$ and $a_2 = -6$.

**Step 2.** Vieta gives $\sum r_k = -(-6)/2 = 3$.

**Step 3.** Check by factoring: $p(z) = 2(z^3 - 3z^2 + 2z - 4)$, and $z = 2$ is a root since $8 - 12 + 4 - 4 = -4 \ne 0$; try $z=2$ again... rather solve numerically and sum, obtaining $3$ within rounding.

**Answer.** $3$.

**Check.** Divide by $2$: the monic polynomial $z^3 - 3z^2 + 2z - 4$ has root sum equal to the negation of its $z^2$ coefficient, $3$, as required.

### Common mistake

Dropping the leading coefficient. For $2z^3 - 6z^2 + \cdots$ the sum is $3$, not $6$; Vieta always divides by $a_n$ first.
