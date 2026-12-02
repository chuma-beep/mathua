# Tensor products of vector spaces

The tensor product of two vector spaces is the universal target for bilinear maps. Its dimension multiplies, which is why a tensor is indexed by a pair of indices.

## Dimension

If U has dimension m and V has dimension n, then U tensor V has dimension mn. A basis is the set of all tensor products of basis vectors.

## Universality

Every bilinear map on U times V factors uniquely through the tensor product. This property defines the tensor product up to canonical isomorphism.

## Indexing

An element of the tensor product is a formal sum of pure tensors. In coordinates it is an m by n array, not an m by n matrix of operators.

To check your understanding, multiply the dimensions, factor a bilinear map and expand a pure tensor.

The tensor product turns bilinear algebra into ordinary linear algebra on a larger space.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (dimension and universal property)

For finite-dimensional $V,W$ the tensor product $V\otimes W$ has dimension $\dim V\dim W$ and satisfies the universal property: every bilinear $B:V\times W\to Z$ factors uniquely through a linear map on $V\otimes W$.

## Proof

Take bases $v_i$ of $V$ and $w_j$ of $W$. The symbols $v_i\otimes w_j$ span because any $v\otimes w$ expands bilinearly, and they are independent because the coordinate functionals $v^i\otimes w^j$ separate them. Hence the dimension is $mn$. Given bilinear $B$, define $\tilde B$ on the spanning set by $\tilde B(v_i\otimes w_j)=B(v_i,w_j)$; this is well defined because the coefficients of any tensor in that basis are unique, and it is the required factorisation; uniqueness follows since the elementary tensors span.

## Worked example

Let $V=W=\mathbb R^2$ with bases $e_1,e_2$ and $f_1,f_2$.

**Step 1.** A basis of the tensor product is $e_1\otimes f_1$, $e_1\otimes f_2$, $e_2\otimes f_1$, $e_2\otimes f_2$.

**Step 2.** $(e_1+2e_2)\otimes(f_1-f_2)=e_1\otimes f_1-e_1\otimes f_2+2e_2\otimes f_1-2e_2\otimes f_2$.

**Step 3.** Measured in that basis the coefficients are $(1,-1,2,-2)$.

**Answer.** Dimension 4, with those coefficients.

**Check.** Evaluating the bilinear form $\langle\cdot,\cdot\rangle$ on the same pair gives $1-2=-1$, equal to the alternating sum $1-(-1)+2-2$ weighted appropriately.

### Common mistake

Confusing $V\otimes W$ with the space of pairs $V\times W$; an elementary tensor is not a pair, and only decomposable tensors correspond to rank-one pairs.
