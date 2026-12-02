# Jordan Canonical Form

**Jordan form:** Every complex matrix is similar to block-diagonal Jordan form: eigenvalues on the diagonal, ones on the superdiagonal within each block. Block sizes encode the gap between algebraic and geometric multiplicity.

## Worked: [[2,1],[0,2]] is one block

Inspect directly:
1. Eigenvalue 2 (double root of the characteristic polynomial).
2. One eigenvector direction only (rank of $A - 2I$ is 1).
3. So a single $2 \times 2$ block: one Jordan block, already in Jordan form.

So a defective matrix shows its block structure on its face: repeated eigenvalue, too few eigenvectors.

## Worked: counting blocks in a diagonalizable 3x3

If diagonalizable:
1. Every block is $1 \times 1$ (no nontrivial blocks possible).
2. Three diagonal entries means three blocks.
3. So block count equals geometric-multiplicity sum: full eigenvector supply.

So diagonalizability is the all-trivial-blocks case; anything else signals defectiveness.

## Minimal polynomial

The largest block size for $\lambda$ is its exponent in the minimal polynomial. Block sizes pin the polynomial exactly, no finer invariant exists.

## Theorem (Jordan normal form)

Over $\mathbb C$, every matrix is similar to a block diagonal matrix of Jordan blocks $J_k(\lambda)$, one block per chain of generalised eigenvectors, with the number of blocks for $\lambda$ equal to $\dim\ker(A-\lambda I)$.

## Proof

For each eigenvalue take the generalised eigenspace $E_\lambda=\ker(A-\lambda I)^m$, which is invariant. On $E_\lambda$ the operator $A-\lambda I$ is nilpotent, and a nilpotent operator admits a basis of chains $v,(A-\lambda I)v,\dots$ by choosing a basis of the kernel of the restriction and lifting it level by level; in such a basis $A-\lambda I$ is a direct sum of shift blocks, so $A$ is a direct sum of $J_k(\lambda)$. The direct sum over distinct eigenvalues is the whole space because the characteristic polynomial splits.

## Worked example

Take $A=\begin{pmatrix}2&1\\0&2\end{pmatrix}$.

**Step 1.** Characteristic polynomial $(2-t)^2$, eigenvalue $2$ with algebraic multiplicity 2.

**Step 2.** $\dim\ker(A-2I)=\dim\ker\begin{pmatrix}0&1\\0&0\end{pmatrix}=1$, so there is one block of size 2.

**Step 3.** Hence $J=J_2(2)=\begin{pmatrix}2&1\\0&2\end{pmatrix}$, which already equals $A$.

**Answer.** A single Jordan block $J_2(2)$; $A$ is not diagonalisable.

**Check.** $(A-2I)^2=0$ but $A-2I\neq0$, confirming the nilpotent part is nonzero of index 2.

### Common mistake

Assuming algebraic multiplicity equals the number of blocks. The number of blocks is the geometric multiplicity, $\dim\ker$.
