# Resultants of split polynomials

The resultant of two polynomials vanishes exactly when they share a root, and for linear factors it is a product of differences.

## Definition

For monic polynomials with roots \(a_{i}\) and \(b_{j}\), the resultant is \(\prod_{i,j}(a_{i}-b_{j})\).

## Linear factors

For \((z-a)(z-b)\) and \((z-c)\), the resultant is \((a-c)(b-c)\).

## Common roots

The resultant is zero precisely when some \(a_{i}\) equals some \(b_{j}\), which is a shared root.

To check your understanding, form the root differences, list both root sets and test for a shared root.

The resultant is a single number that detects a shared factor.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (resultant detects a common root)

For polynomials $f$ of degree $m$ and $g$ of degree $n$, the resultant $\operatorname{Res}(f,g) = a_m^n b_n^m \prod_{i,j}(\alpha_i - \beta_j)$ vanishes if and only if $f$ and $g$ share a root.

## Proof

The product is zero exactly when some $\alpha_i = \beta_j$. As a polynomial in the coefficients it equals the determinant of the Sylvester matrix, which also vanishes exactly when the two polynomials have a common factor: a common root gives a nonzero polynomial $A f + B g = 0$ with $\deg A < n$, $\deg B < m$, and such a pair exists iff the Sylvester matrix is singular.

## Worked example

Decide whether $f(z) = z^2 - 3z + 2$ and $g(z) = z^2 - 4z + 4$ share a root.

**Step 1.** Roots of $f$: $1$ and $2$. Roots of $g$: $2$ with multiplicity $2$.

**Step 2.** The common root is $2$; the product $\prod(\alpha_i - \beta_j)$ contains the factor $(2-2) = 0$.

**Step 3.** Hence the resultant is $0$.

**Answer.** Yes, at $z = 2$.

**Check.** Compute $\gcd$ by the Euclidean algorithm: $f - g = z - 2$, and $z-2$ divides both, confirming a shared linear factor.

### Common mistake

Concluding that a non-zero resultant means the polynomials are coprime as integers, or that a zero resultant means they are equal. Zero means a common factor exists; distinct quadratics can share exactly one root, as here.
