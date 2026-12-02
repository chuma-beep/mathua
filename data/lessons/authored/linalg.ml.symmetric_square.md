# Symmetric squares

The symmetric square is the quotient of the tensor square by the relation that swaps the two factors. Its dimension counts unordered pairs of basis vectors.

## Basis

A basis is indexed by unordered pairs of basis vectors, including repeated vectors. For dimension n that gives n(n+1)/2 basis elements.

## Quadratic forms

Symmetric bilinear forms and quadratic forms on V correspond to linear functionals on the symmetric square. Polarisation recovers the form from its diagonal.

## Symmetry

The projection onto the symmetric square averages a tensor with its swap. A pure tensor maps to the symmetrised product of its two vectors.

To check your understanding, count unordered pairs, identify the dual and average with the swap.

The symmetric square carries the polynomial degree-two data of a vector space.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (dimension of the symmetric square)

The symmetric square $S^2V$ has dimension $\frac{n(n+1)}{2}$, realised as the quotient of $V\otimes V$ by $v\otimes w-w\otimes v$.

## Proof

Symmetric bilinear forms on $V$ have dimension $n(n+1)/2$ because such a form is determined by its values on pairs $i\le j$, and each of those can be prescribed freely. Since $S^2V$ is the dual of that space, it has the same dimension, with basis the products $e_ie_j$ for $i\le j$ (writing the symmetric product). Counting pairs with repetition from $n$ elements gives $n(n+1)/2$.

## Worked example

Let $V=\mathbb R^2$.

**Step 1.** The basis of $S^2V$ is $e_1^2$, $e_1e_2$, $e_2^2$.

**Step 2.** $\frac{2\cdot3}{2}=3$.

**Step 3.** The quadratic form $q(x,y)=x^2+2xy+3y^2$ has coordinates $(1,2,3)$ in that basis (the cross term is doubled when written as $b\,e_1e_2$).

**Answer.** Dimension 3, with $q$ represented by $(1,2,3)$.

**Check.** $q$ evaluated at $(0,1)$ gives 3, the $e_2^2$ coefficient.

### Common mistake

Counting ordered pairs, which gives $n^2$; the symmetric square identifies $e_1e_2$ with $e_2e_1$.
