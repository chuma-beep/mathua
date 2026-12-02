# Symmetric polynomials

A symmetric polynomial is unchanged by every permutation of its variables. The elementary symmetric polynomials generate all of them.

## Elementary symmetric polynomials

The elementary symmetric polynomial e k is the sum of all products of k distinct variables. For three variables, e2 is ab plus ac plus bc and e3 is abc. These are the coefficients that appear in a monic polynomial with roots the variables.

## Power sums

A power sum p k is the sum of the k th powers of the variables. Newton identities convert power sums into elementary symmetric polynomials. For three variables, p2 is e1 squared minus 2e2.

## The fundamental theorem

Every symmetric polynomial in n variables is a polynomial in the elementary symmetric polynomials. This is why symmetric questions can be answered by computing e1, e2 and e3. The representation is unique when the variables are independent.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

## Theorem (Fundamental theorem of symmetric polynomials)

Every symmetric polynomial in $R[x_1,\ldots,x_n]$ is a polynomial in the elementary symmetric functions $e_1, \ldots, e_n$, and the expression is unique.

## Proof

Order monomials lexicographically and take the leading term of a symmetric $f$, say $x_1^{a_1}\cdots x_n^{a_n}$. Symmetry forces $a_1 \ge a_2 \ge \cdots \ge a_n$, and subtracting the appropriate product $e_1^{b_1}\cdots$ of elementary functions cancels the leading term, strictly decreasing it. Induction on the leading term terminates because the exponents decrease in a well order. Uniqueness holds because the $e_i$ are algebraically independent: a relation among them would give a polynomial vanishing on all of $R^n$, hence identically zero.

## Worked example

Express $x^2 + y^2$ in elementary symmetric functions.

**Step 1.** $e_1 = x + y$ and $e_2 = xy$.

**Step 2.** $e_1^2 = x^2 + 2xy + y^2$.

**Step 3.** So $x^2 + y^2 = e_1^2 - 2e_2$.

**Answer.** $x^2 + y^2 = (x+y)^2 - 2xy$.

**Check.** At $x = 1, y = 2$: the left side is $5$ and the right side is $9 - 4 = 5$, confirming the identity.

### Counterexample

The theorem is for symmetric polynomials, and near-symmetric expressions escape it. The polynomial $x^2y + xy^2 = xy(x+y) = e_1e_2$ is symmetric, but $x^2y + y^2z + z^2x$ is not symmetric: swapping $x$ and $y$ gives a different polynomial. Cyclic symmetry is weaker than full symmetry, and the elementary symmetric functions generate only the fully symmetric ones.
