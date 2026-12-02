# Idempotent matrices

An idempotent matrix satisfies A squared equal to A. It behaves like a projection, keeping one part of a vector and discarding the rest.

## Projection matrices

An idempotent matrix is a projection. Applying it twice gives the same result as applying it once. Its eigenvalues are 0 and 1, and its trace equals its rank.

## Trace and rank

The trace of an idempotent matrix is an integer between 0 and the dimension. It equals the number of eigenvalues equal to 1, which is the rank. The trace is therefore a quick check on a proposed projection.

## The idempotent test

Square the matrix and compare every entry with the original. Equality in all four positions means the matrix is idempotent. A single mismatch is enough to reject it.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (idempotents are projections)

If $P^2=P$ then $P$ is diagonalisable with eigenvalues in $\{0,1\}$, $\operatorname{im}P=\ker(I-P)$, and $\mathbb F^n=\ker P\oplus\operatorname{im}P$.

## Proof

$x=Px+(x-Px)$ decomposes any vector into a part in the image and a part killed by $P$, since $P(x-Px)=Px-P^2x=0$; the two subspaces intersect only at 0 because $Px=0$ and $x=Py$ give $x=P^2y=Py=0$. On the image $P$ acts as the identity. Hence the minimal polynomial divides $t(t-1)$ and $P$ is diagonalisable with the stated eigenvalues.

## Worked example

Take the oblique projection $P=\begin{pmatrix}1&1\\0&0\end{pmatrix}$.

**Step 1.** $P^2=\begin{pmatrix}1&1\\0&0\end{pmatrix}=P$.

**Step 2.** Trace 1 and determinant 0, so eigenvalues 1 and 0.

**Step 3.** $\operatorname{im}P=\operatorname{span}(1,0)$ and $\ker P=\operatorname{span}(1,-1)$; these span $\mathbb R^2$.

**Answer.** A projection onto the $x$-axis along the direction $(1,-1)$.

**Check.** $P(1,-1)=(0,0)$ and $P(1,0)=(1,0)$, as required.

### Common mistake

Assuming every idempotent is orthogonal. Only symmetric idempotents satisfy $P^T=P$; this one does not, since $P^T\neq P$.
