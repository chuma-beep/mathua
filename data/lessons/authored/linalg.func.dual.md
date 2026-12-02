# The dual space

The dual space consists of all linear functionals on a vector space. It has the same finite dimension, but its elements are covectors rather than vectors.

## Dimension

A finite-dimensional space and its dual have equal dimension. The dual basis pairs each functional with one basis vector and annihilates the others.

## Pairing

Evaluation is a bilinear pairing between the space and its dual. In coordinates it is the dot product of a row vector with a column vector.

## Double dual

The double dual has the same dimension again. The canonical map into it is injective, and in finite dimension it is an isomorphism.

To check your understanding, match the dimension, evaluate a functional and map into the double dual.

The dual space is where coordinates live, which is why row vectors and column vectors behave differently.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the dual space has the same dimension)

The dual $V^*=\mathrm{Hom}(V,\mathbb F)$ has $\dim V^*=\dim V$, and if $e_1,\dots,e_n$ is a basis then the coordinate functionals $e^i(e_j)=\delta^i_j$ form its dual basis.

## Proof

A linear functional is determined by its values on a basis, so $\Phi:V^*\to\mathbb F^n$, $\varphi\mapsto(\varphi(e_1),\dots,\varphi(e_n))$ is linear and injective; it is surjective because for any tuple $(a_i)$ the rule $\varphi(\sum c_je_j)=\sum c_ja_j$ defines a functional. Hence $V^*\cong\mathbb F^n$. The functionals $e^i$ have exactly the required values, and there are $n$ of them, so they form a basis.

## Worked example

In $\mathbb R^3$ with the standard basis, consider $\varphi(x,y,z)=2x-3y+z$.

**Step 1.** Its coordinate vector in the dual basis is $(2,-3,1)$.

**Step 2.** Its null space is $2x-3y+z=0$, a plane of dimension 2.

**Step 3.** Rank-nullity in the dual picture: $\dim\ker\varphi=3-1=2$, matching.

**Answer.** $\varphi=2e^1-3e^2+e^3$, kernel of dimension 2.

**Check.** $\varphi(e_1)=2$, $\varphi(e_2)=-3$, $\varphi(e_3)=1$, the stated coordinates.

### Common mistake

Identifying $V$ with $V^*$ using coordinates when no inner product has been fixed; the correspondence needs a form such as the Riesz map.
