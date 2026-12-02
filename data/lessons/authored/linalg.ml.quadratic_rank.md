# Rank of a quadratic form

A quadratic form is a homogeneous polynomial of degree two. Over fields away from characteristic two, its rank equals the rank of the associated symmetric bilinear form.

## Polar form

The polar form recovers a symmetric bilinear form from a quadratic form. The factor of one half appears, so characteristic two needs separate treatment.

## Diagonalisation

A quadratic form can be diagonalised by completing squares. The number of nonzero diagonal entries is its rank.

## Zero set

The rank controls the size of the zero set. A form of full rank has a nondegenerate quadric, while a low-rank form has a cone of zeros.

To check your understanding, recover the bilinear form, complete squares and relate rank to the quadric.

Completing squares is the coordinate proof that every quadratic form has a diagonal normal form.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (rank of a quadratic form)

The rank of a quadratic form is the rank of its symmetric matrix, and equals the number of nonzero terms in a diagonalisation; the form is nondegenerate exactly when that rank is $n$.

## Proof

By the spectral theorem over $\mathbb R$, or by completing squares over any field of characteristic not two, the form is equivalent to $\sum d_ix_i^2$ with $d_i\neq0$ for exactly $r$ indices; the transformation is a change of basis, so the rank is invariant and equals $r$. The form is nondegenerate iff no nonzero $v$ satisfies $B(v,\cdot)=0$, which for a diagonal form means all $d_i\neq0$.

## Worked example

Take $q(x,y,z)=x^2-y^2$.

**Step 1.** The symmetric matrix is $\mathrm{diag}(1,-1,0)$.

**Step 2.** Two nonzero entries, so rank 2.

**Step 3.** The radical is the $z$-axis: $B((0,0,z),\cdot)=0$.

**Answer.** Rank 2 with inertia $(p,q,z)=(1,1,1)$, degenerate along one direction.

**Check.** $q(0,0,1)=0$ and $B((0,0,1),(x,y,z))=0$ for all vectors, so the radical contains it.

### Common mistake

Confusing rank with the number of nonzero squares after an arbitrary substitution; only diagonalising changes of basis preserve the count.
