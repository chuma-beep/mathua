# Projection onto a Subspace

**Projection:** The projection of $v$ onto a subspace $U$ is the unique vector $p \in U$ such that $v - p$ is orthogonal to $U$. It is the closest point of $U$ to $v$, and for a line spanned by $u$ it is the scalar projection formula $\frac{v \cdot u}{u \cdot u} u$.

## The closest point in a subspace

The residual $v - p$ is perpendicular to the subspace, so Pythagoras gives $\|v - q\|^2 = \|v - p\|^2 + \|p - q\|^2$ for any other $q$ in $U$. The projection therefore minimises distance, which is why least squares is a projection problem.

## Worked: projecting onto a line

1. Project $(3,4)$ onto the line spanned by $(1,1)$.
2. The coefficient is $(3 + 4)/(1 + 1) = 3.5$.
3. So the projection is $3.5(1,1) = (3.5, 3.5)$, and the residual $(3,4) - (3.5,3.5) = (-0.5,0.5)$ is orthogonal to $(1,1)$.

Projecting $(1,3)$ onto the same line gives $2(1,1) = (2,2)$, because $(1+3)/2 = 2$.

## Projection matrices

For a subspace with an orthonormal basis collected as the columns of $Q$, the projection is $p = Q Q^T v$, and the projection matrix is $P = Q Q^T$. More generally $P = A(A^T A)^{-1} A^T$ for any basis matrix $A$. A projection matrix is symmetric and idempotent, $P^2 = P$, which is the algebraic statement that projecting twice changes nothing.

## Theorem (orthogonal projection matrices)

If $Q$ has orthonormal columns spanning $W$, then $P=QQ^{\mathsf T}$ satisfies $P^2=P$, $P^{\mathsf T}=P$, $\mathrm{range}(P)=W$ and $\ker(P)=W^\perp$. Conversely every symmetric idempotent is the orthogonal projection onto its range.

## Proof

$P^2=QQ^{\mathsf T}QQ^{\mathsf T}=Q(Q^{\mathsf T}Q)Q^{\mathsf T}=QQ^{\mathsf T}=P$ because $Q^{\mathsf T}Q=I$, and symmetry is immediate. For $v\in W$, $v=Qc$ and $Pv=Qc=v$. For $v\perp W$, $Q^{\mathsf T}v=0$ so $Pv=0$. Conversely, a symmetric idempotent has eigenvalues in $\{0,1\}$ and is orthogonally diagonalisable, so it projects onto the span of its unit eigenvectors with eigenvalue one.

## Worked example

Project onto $W=\mathrm{span}\{(1,1)\}$.

**Step 1.** $Q=(1,1)^{\mathsf T}/\sqrt2$, so $P=QQ^{\mathsf T}=\tfrac12\begin{pmatrix}1&1\\1&1\end{pmatrix}$.

**Step 2.** $P(3,1)^{\mathsf T}=\tfrac12(4,4)^{\mathsf T}=(2,2)^{\mathsf T}$.

**Step 3.** $P^2=\tfrac14\begin{pmatrix}2&2\\2&2\end{pmatrix}=P$, and $(3,1)-(2,2)=(1,-1)$ is orthogonal to $(1,1)$.

**Answer.** $P=\tfrac12[[1,1],[1,1]]$, projecting $(3,1)$ to $(2,2)$.

**Check.** $P(1,-1)=(0,0)$, so the kernel is the orthogonal complement, as the theorem predicts.

### Common mistake

Writing $P=Q^{\mathsf T}Q$ (a $k\times k$ matrix) instead of $QQ^{\mathsf T}$ (the $n\times n$ operator), or using a non-orthonormal basis and forgetting the $(Q^{\mathsf T}Q)^{-1}$ factor.
