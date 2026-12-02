# Injective, Surjective and Invertible Maps

**Three properties:** A linear map $T: V \to W$ is injective when $T(u) = T(v)$ forces $u = v$, surjective when every vector of $W$ is hit, and invertible when a linear inverse map exists. For finite-dimensional spaces, the three are linked by dimension.

## Three properties of a linear map

Injectivity is a statement about the kernel: $T$ is injective exactly when $\ker T = \{0\}$. Surjectivity is a statement about the image: $T$ is surjective exactly when $\operatorname{im} T = W$. An invertible map must be both, and its inverse is automatically linear.

## Worked: a map that cannot be injective

1. Take a linear map $T: \mathbb{R}^3 \to \mathbb{R}^2$.
2. Its rank is at most the dimension of the codomain, so the rank is at most 2.
3. Rank-nullity gives nullity at least $3 - 2 = 1$, so the kernel contains a nonzero vector and $T$ is not injective.

The same counting shows that a map $\mathbb{R}^2 \to \mathbb{R}^3$ cannot be surjective.

## The square-matrix shortcut

When the domain and codomain have the same finite dimension $n$, injective, surjective and invertible are equivalent. A trivial kernel gives rank $n$, and a map of rank $n$ from an $n$-dimensional space hits everything. For a square matrix this is also the statement that the determinant is nonzero, and the inverse is represented by the inverse matrix.

## Theorem (invertibility criteria)

For a square $A$ the following are equivalent: $A$ is invertible; $\det A\neq0$; $\ker A=\{0\}$; the columns are linearly independent; the rows are linearly independent; $0$ is not an eigenvalue; $Ax=b$ has a unique solution for every $b$.

## Proof

If $\ker A=\{0\}$ then the columns are independent (a dependence is a nonzero kernel vector) and there are $n$ of them in $\mathbb R^n$, so they span and $Ax=b$ is always solvable with $x=A^{-1}b$. Conversely a nontrivial kernel vector obstructs injectivity and hence invertibility. The determinant is the product of eigenvalues, so $\det A\neq0$ exactly when no eigenvalue vanishes, and the row statement follows by applying the column result to $A^{\mathsf T}$.

## Worked example

Compare two matrices.

**Step 1.** $A=\begin{pmatrix}1&2\\2&4\end{pmatrix}$ has $\det=4-4=0$; the second column is twice the first, so the kernel contains $(2,-1)$.

**Step 2.** $B=\begin{pmatrix}1&2\\0&3\end{pmatrix}$ has $\det=3\neq0$, so it is invertible with $B^{-1}=\tfrac13\begin{pmatrix}3&-2\\0&1\end{pmatrix}$.

**Step 3.** $B$'s eigenvalues $1,3$ are both nonzero, consistent with the criterion.

**Answer.** $A$ is singular, $B$ invertible.

**Check.** $BB^{-1}=\tfrac13\begin{pmatrix}3&0\\0&3\end{pmatrix}=I$, while $A(2,-1)^{\mathsf T}=(0,0)^{\mathsf T}$.

### Common mistake

Checking only that the determinant is small. A tiny but nonzero determinant means invertible and ill-conditioned, not singular; the condition number is the right measure of trouble.
