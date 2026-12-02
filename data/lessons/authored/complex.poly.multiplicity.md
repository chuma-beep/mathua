# Roots and multiplicity

A root of multiplicity k accounts for k factors, and the multiplicities sum to the degree.

## Multiplicity

The multiplicity is the largest \(k\) such that \((z-r)^{k}\) divides the polynomial.

## Distinct roots

The number of distinct roots is the degree minus the sum of the repetitions beyond the first.

## Degree count

The multiplicities of all distinct roots add up to the degree, which is the factorisation statement again.

To check your understanding, divide by the factor, count the distinct values and sum the multiplicities.

Multiplicity keeps the root count equal to the degree.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (multiplicity and derivatives)

For a polynomial $p$ and a root $w$, the multiplicity of $w$ equals the smallest $m \ge 1$ with $p^{(m)}(w) \ne 0$. Equivalently, $w$ is a root of multiplicity $m$ iff $p(w) = p'(w) = \cdots = p^{(m-1)}(w) = 0$ and $p^{(m)}(w) \ne 0$.

## Proof

Write the Taylor expansion at $w$: $p(z) = \sum_{k\ge0}\frac{p^{(k)}(w)}{k!}(z-w)^k$. The first nonzero coefficient sits at $k = m$ exactly when the derivatives below $m$ vanish and the $m$-th does not, and then $p(z) = (z-w)^m g(z)$ with $g(w) = p^{(m)}(w)/m! \ne 0$. By the earlier factorisation criterion that is precisely multiplicity $m$.

## Worked example

Find the multiplicity of $w = 1$ as a root of $p(z) = z^4 - 2z^3 + 2z - 1$.

**Step 1.** $p(1) = 1 - 2 + 2 - 1 = 0$.

**Step 2.** $p'(z) = 4z^3 - 6z^2 + 2$, so $p'(1) = 4 - 6 + 2 = 0$.

**Step 3.** $p''(z) = 12z^2 - 12z$, so $p''(1) = 0$.

**Step 4.** $p^{(3)}(z) = 24z - 12$, so $p^{(3)}(1) = 12 \ne 0$. Multiplicity is $3$.

**Answer.** Multiplicity $3$; indeed $p(z) = (z-1)^3(z+1)$, since expanding gives $z^4 - 2z^3 + 2z - 1$.

**Check.** $p'(1) = 12 - 12 = 0$ and $p$ changes sign at $1$ with a cubic flattening, consistent with odd multiplicity.

### Common mistake

Testing only $p(w) = 0$ and $p'(w) = 0$ and concluding multiplicity two. Here $p''$ also vanishes, so the multiplicity is three; the test must continue until a nonzero derivative.
