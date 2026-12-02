# Resultants

Resultants studies the resultant detects a common root of two polynomials without solving them. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The resultant of two linear polynomials

The resultant of two linear polynomials starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Common roots

Common roots carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The product formula

The product formula interprets the result and checks it against the definition. Compare with a second example and state what the answer means in resultants.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (The resultant detects common roots)

For $f = a_m\prod_i (x - \alpha_i)$ and $g = b_n\prod_j (x - \beta_j)$ over a field, the resultant satisfies $\operatorname{Res}(f,g) = a_m^n b_n^m\prod_{i,j}(\alpha_i - \beta_j)$, it vanishes exactly when $f$ and $g$ have a common root in an algebraic closure, and it lies in the coefficient ring when the coefficients do.

## Proof

The product formula is symmetric in the roots of each polynomial separately, so it is a polynomial in the coefficients by the fundamental theorem of symmetric polynomials. It vanishes exactly when some $\alpha_i = \beta_j$, which is a common root. The Sylvester determinant expression shows the same polynomial, so the two definitions agree; over a general ring the determinant has coefficients in that ring.

## Worked example

Compute $\operatorname{Res}(x^2 - 2, x - 1)$.

**Step 1.** The roots of $x^2 - 2$ are $\pm\sqrt2$, and of $x - 1$ is $1$.

**Step 2.** The product is $(1 - \sqrt2)(1 + \sqrt2) = 1 - 2 = -1$.

**Step 3.** Normalising with $a_m^n b_n^m = 1^1\cdot1^2 = 1$ gives $-1$.

**Answer.** The resultant is $-1$, nonzero, so the polynomials share no root.

**Check.** $x = 1$ gives $1 - 2 = -1 \ne 0$, confirming no common root and matching the sign.

### Counterexample

The resultant can vanish without a common factor in the coefficient field, which is why the theorem says algebraic closure. Over $\mathbb{F}_2$ the polynomials $x^2 + x + 1$ and $x + 1$ have resultant $1 + 1 + 1 = 1$, nonzero, so no issue arises; a genuine subtlety is that $\operatorname{Res}(f, g) = 0$ does not by itself exhibit a common factor in $K[x]$, only a common root after extending scalars, as with $x^2 - 2$ and $x^2 - 2x$ over $\mathbb{Q}$ where the common factor exists but the shared root is clearer geometrically.
