# Discriminants of polynomials

Discriminants of polynomials studies the discriminant records when a polynomial has a repeated root and how its roots are distributed. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The quadratic discriminant

The quadratic discriminant starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Repeated roots

Repeated roots carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The sign

The sign interprets the result and checks it against the definition. Compare with a second example and state what the answer means in discriminants of polynomials.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (The discriminant and repeated roots)

For $f = a_n\prod_i(x - \alpha_i)$ of degree $n$, the discriminant $\Delta(f) = a_n^{2n-2}\prod_{i<j}(\alpha_i - \alpha_j)^2$ vanishes exactly when $f$ has a repeated root, and it equals $(-1)^{n(n-1)/2}a_n^{-1}\operatorname{Res}(f,f')$.

## Proof

Each factor $(\alpha_i - \alpha_j)^2$ is positive in the sense of being a square, and vanishes exactly when two roots coincide, so the product vanishes exactly then. The relation to the resultant comes from $f'(x) = a_n\sum_i\prod_{j \ne i}(x - \alpha_j)$, so $\operatorname{Res}(f,f') = a_n^{n-1}\prod_i f'(\alpha_i) = a_n^{2n-2}\prod_{i\ne j}(\alpha_i - \alpha_j)$, and each unordered pair appears twice, giving the stated formula with the sign from ordering.

## Worked example

Compute the discriminant of $x^2 + bx + c$.

**Step 1.** The roots satisfy $\alpha + \beta = -b$ and $\alpha\beta = c$.

**Step 2.** $(\alpha - \beta)^2 = (\alpha+\beta)^2 - 4\alpha\beta = b^2 - 4c$.

**Step 3.** With $a_2 = 1$ and $n = 2$, $\Delta = b^2 - 4c$.

**Answer.** $\Delta = b^2 - 4c$, the familiar quadratic discriminant.

**Check.** For $x^2 - 3x + 2$ the roots are $1$ and $2$, so $\Delta = 9 - 8 = 1 = (1-2)^2$, matching the product formula.

### Counterexample

A vanishing discriminant signals a repeated root over the algebraic closure, not necessarily over the ground field. Over $\mathbb{F}_2$ the polynomial $x^2 + x + 1$ has discriminant $1 - 4 = -3 \equiv 1$, nonzero, so it is separable; but $x^2 + 1$ over $\mathbb{F}_2$ equals $(x+1)^2$, with discriminant $0 - 4 = 0$, and indeed it is a square. The criterion is about the algebraic closure, so a polynomial with no root in $K$ can still have a repeated root after extension.
