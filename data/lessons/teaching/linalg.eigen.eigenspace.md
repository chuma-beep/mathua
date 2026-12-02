# Eigenspaces and Algebraic Multiplicity

An eigenvalue tells us that some nonzero vector is only stretched by a matrix. The set of all such vectors, together with zero, is a subspace. Its size measures how much of the space the eigenvalue actually controls.

## The Eigenspace of an Eigenvalue

For an eigenvalue $\lambda$ of $A$, the eigenspace is

$$E_\lambda = \ker(A - \lambda I).$$

It contains the zero vector and every eigenvector for $\lambda$. Because it is a null space, it is a subspace. Solving $(A - \lambda I)x = 0$ gives a basis, and the number of free variables is its dimension.

## Geometric Multiplicity

The geometric multiplicity of $\lambda$ is $\dim E_\lambda$, equivalently $n - \operatorname{rank}(A - \lambda I)$. It is the number of independent eigenvectors available for that eigenvalue. It is always at least one when $\lambda$ is an eigenvalue.

## Algebraic versus Geometric Multiplicity

The algebraic multiplicity is the power of $(t - \lambda)$ in the characteristic polynomial. The geometric multiplicity can never exceed it. A matrix is diagonalisable exactly when the geometric multiplicities add up to $n$, which happens exactly when every eigenvalue has geometric multiplicity equal to its algebraic multiplicity.

## Theorem (eigenspaces are null spaces)

For an eigenvalue $\lambda$, the set $E_\lambda=\{v:Av=\lambda v\}$ is the null space of $A-\lambda I$, hence a subspace. Its dimension, the geometric multiplicity, is at most the algebraic multiplicity of $\lambda$ in the characteristic polynomial.

## Proof

$E_\lambda=\ker(A-\lambda I)$ is a kernel, so it is closed under addition and scalar multiplication and contains 0. For the inequality, choose a basis of $E_\lambda$ and extend it to a basis of the whole space; in that basis $A-\lambda I$ has a block of zeros of size $\dim E_\lambda$, so the factor $(\lambda-\mu)^{\dim E_\lambda}$ divides the characteristic polynomial.

## Worked example

Find $E_2$ for $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$.

**Step 1.** $A-2I=\begin{pmatrix}2&1\\2&1\end{pmatrix}$, whose rows are identical so the rank is 1.

**Step 2.** The null space is $\{(x,y):2x+y=0\}=\mathrm{span}\{(1,-2)\}$.

**Step 3.** The nullity is $2-1=1$, matching the algebraic multiplicity of the simple root 2.

**Answer.** $E_2=\mathrm{span}\{(1,-2)\}$, dimension 1.

**Check.** $A(1,-2)=(4-2,\,2-6)=(2,-4)=2(1,-2)$, so the generator is genuinely an eigenvector and the space is closed under scaling.

### Common mistake

Reporting the algebraic multiplicity as the dimension of the eigenspace. For $A=\begin{pmatrix}1&1\\0&1\end{pmatrix}$ the eigenvalue 1 has multiplicity 2 but $E_1$ is one-dimensional.
