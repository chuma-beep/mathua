# Fourier analysis on finite groups

Fourier analysis on a finite group expands functions in matrix coefficients of irreducible representations. For abelian groups it reduces to characters.

## Expansion

A function on a finite group is a linear combination of matrix coefficients of its irreducibles.

## Abelian case

An abelian group of order n has n characters, and the Fourier transform is an isomorphism of the function space.

## Inversion

The inverse transform averages the coefficients over the group.

To check your understanding, choose coefficients, count characters and average the coefficients.

Representation theory is Fourier analysis without commutativity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Fourier analysis on finite abelian groups)

Let $G$ be finite abelian. The characters $\hat G$ form a group isomorphic to $G$, and the Fourier transform $\hat f(\chi) = \sum_{g} f(g)\overline{\chi(g)}$ is invertible with $f(g) = \frac{1}{|G|}\sum_\chi \hat f(\chi)\chi(g)$ and Parseval $\sum_g |f(g)|^2 = \frac{1}{|G|}\sum_\chi |\hat f(\chi)|^2$.

## Proof

The characters are homomorphisms to the circle group and form a group under pointwise multiplication, isomorphic to $G$ via the classification of finite abelian groups and Pontryagin duality in the finite case. The orthogonality relations $\sum_g \chi(g)\overline{\psi(g)} = |G|\delta_{\chi\psi}$ make the transform matrix unitary up to the factor $|G|$, so the inversion formula and Parseval identity follow by direct computation.

## Worked example

Compute the Fourier transform of the delta function at $0$ on $\mathbb{Z}_n$.

**Step 1.** $\hat f(\chi) = \sum_g f(g)\overline{\chi(g)} = \overline{\chi(0)} = 1$ for every character.

**Step 2.** The inverse formula gives $f(g) = \frac{1}{n}\sum_\chi \chi(g)$, which equals $1$ at $g = 0$ and $0$ elsewhere by orthogonality.

**Step 3.** Parseval reads $1 = \frac{1}{n}\cdot n$, consistent.

**Answer.** The delta function transforms to the constant function $1$.

**Check.** Both sides of Parseval are $1$, confirming the normalisation with the $1/|G|$ factor.

### Counterexample

The theory requires commutativity, and nonabelian groups need matrix-valued Fourier coefficients. For $S_3$ the characters do not separate the elements, since the transpositions all have the same character values, and a function supported on one transposition cannot be recovered from scalar character sums. The nonabelian transform uses the irreducible representations as matrix coefficients, with dimension-squared weights.
