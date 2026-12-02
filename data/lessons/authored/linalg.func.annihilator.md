# Annihilators

The annihilator of a subspace is the set of functionals that vanish on it. Its dimension is the codimension of the subspace.

## Dimension

If W has dimension k inside an n-dimensional space, its annihilator has dimension n minus k. This is the dual statement of rank-nullity.

## Duality

Taking annihilators reverses inclusions. The annihilator of the annihilator recovers the original subspace in finite dimension.

## Orthogonality

With an inner product, the annihilator corresponds to the orthogonal complement. The correspondence sends a functional to its Riesz vector.

To check your understanding, subtract the dimension, reverse an inclusion and identify the complement.

Annihilators turn statements about subspaces into statements about functionals without changing dimensions.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the annihilator has complementary dimension)

For a subspace $U\subseteq V$, the annihilator $U^{\circ}=\{\varphi\in V^*:\varphi|_U=0\}$ satisfies $\dim U+\dim U^{\circ}=\dim V$, and $(U^{\circ})^{\circ}=U$ under the natural identification of $V$ with $V^{**}$.

## Proof

Extend a basis $u_1,\dots,u_k$ of $U$ to a basis of $V$ and let $e^1,\dots,e^n$ be the dual basis. A functional $\varphi=\sum a_ie^i$ vanishes on $U$ exactly when $a_1=\cdots=a_k=0$, so $U^\circ=\mathrm{span}(e^{k+1},\dots,e^n)$ and has dimension $n-k$. For the second claim, every $u\in U$ is annihilated by $U^\circ$, so $U\subseteq (U^\circ)^\circ$; the dimensions agree because $\dim(U^\circ)^\circ=n-(n-k)=k$.

## Worked example

In $\mathbb R^3$ let $U=\mathrm{span}(1,1,0)$.

**Step 1.** A functional $\varphi=(a,b,c)$ annihilates $U$ iff $a+b=0$.

**Step 2.** Hence $U^{\circ}=\mathrm{span}\{(1,-1,0),(0,0,1)\}$, dimension 2.

**Step 3.** $1+2=3=\dim\mathbb R^3$, as the theorem requires.

**Answer.** $U^{\circ}$ is the plane $x+y=0$ in the dual, spanned by $(1,-1,0)$ and $(0,0,1)$.

**Check.** $(1,-1,0)$ applied to $(1,1,0)$ gives $1-1=0$, and $(0,0,1)$ gives 0.

### Common mistake

Confusing the annihilator, which lives in the dual, with the orthogonal complement, which lives in $V$ and needs an inner product.
