# The Spectral Theorem

**Spectral theorem:** Every real symmetric matrix is orthogonally diagonalizable. There is an orthogonal matrix $Q$ and a diagonal matrix $\Lambda$ with real entries such that $A = Q\Lambda Q^T$, so the columns of $Q$ are an orthonormal basis of eigenvectors.

## Symmetric matrices have real eigenvalues

If $Ax = \lambda x$ with $x$ nonzero, then $\lambda\|x\|^2 = x^T A x$. For a real symmetric $A$ the scalar $x^T A x$ is real, so $\lambda$ is real. Eigenvectors for distinct eigenvalues are orthogonal: symmetry turns $x^T A y$ into both $\mu x^T y$ and $\lambda x^T y$, forcing $(\lambda - \mu)x^T y = 0$.

## Worked: orthogonally diagonalizing a symmetric matrix

1. Take $A = [[2, 1], [1, 2]]$.
2. The characteristic polynomial is $(2-\lambda)^2 - 1 = \lambda^2 - 4\lambda + 3$, so the eigenvalues are 3 and 1.
3. Eigenvectors are $(1,1)$ for 3 and $(1,-1)$ for 1; they are orthogonal, and normalizing gives $Q = \frac{1}{\sqrt2}[[1,1],[1,-1]]$.

## Why orthogonality matters

An orthonormal eigenbasis means $Q^{-1} = Q^T$, so no matrix inverse is needed. The decomposition exposes a quadratic form as a weighted sum of squares, which is the basis for definiteness tests and for principal component analysis. It also makes powers easy: $A^k = Q\Lambda^k Q^T$, because the inner $Q^TQ$ factors collapse to the identity.

## Theorem (real spectral theorem)

A real symmetric matrix is orthogonally diagonalisable: there is an orthogonal $Q$ with $Q^{\mathsf T}AQ=\mathrm{diag}(\lambda_1,\dots,\lambda_n)$ and every $\lambda_i$ real. Eigenvectors for distinct eigenvalues are orthogonal.

## Proof

Over $\mathbb C$ the matrix has an eigenvector $v$ with eigenvalue $\lambda$. Since $A$ is real and symmetric, $\lambda\|v\|^2=\langle Av,v\rangle=\langle v,Av\rangle=\overline\lambda\|v\|^2$, so $\lambda$ is real and $v$ can be taken real. For distinct $\lambda\neq\mu$ with eigenvectors $u,w$: $\lambda\langle u,w\rangle=\langle Au,w\rangle=\langle u,Aw\rangle=\mu\langle u,w\rangle$, so $\langle u,w\rangle=0$. Inducting on the orthogonal complement of $u$ gives a full orthonormal eigenbasis.

## Worked example

Diagonalise $A=\begin{pmatrix}2&1\\1&2\end{pmatrix}$ orthogonally.

**Step 1.** The characteristic polynomial is $(2-\lambda)^2-1$, so $\lambda=1,3$.

**Step 2.** For $\lambda=1$: $(1,1)(x,y)^{\mathsf T}=0$ gives $(1,-1)/\sqrt2$. For $\lambda=3$: $(-1,1)(x,y)^{\mathsf T}=0$ gives $(1,1)/\sqrt2$.

**Step 3.** $Q=\tfrac1{\sqrt2}\begin{pmatrix}1&1\\-1&1\end{pmatrix}$ and $Q^{\mathsf T}AQ=\mathrm{diag}(1,3)$.

**Answer.** $A=Q\,\mathrm{diag}(1,3)\,Q^{\mathsf T}$.

**Check.** $AQ$ has columns $(1,-1)/\sqrt2$ and $3(1,1)/\sqrt2$, which are $Q$ times the diagonal entries, and $Q^{\mathsf T}Q=I$.

### Common mistake

Assuming symmetry guarantees distinct eigenvalues. It only guarantees a real orthonormal basis; $A=I$ has a repeated eigenvalue and every basis works.
