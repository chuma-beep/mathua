# The Matrix of a Linear Transformation

A linear transformation is determined by what it does to a basis. Once the images of the basis vectors are known, every other input is fixed by linearity. A matrix is simply the record of those images in a chosen pair of bases.

## Images of Basis Vectors

Let $T$ be linear and let $e_1, \ldots, e_n$ be the standard basis of $\mathbb{R}^n$. Every vector is a combination $x = x_1 e_1 + \cdots + x_n e_n$. Linearity gives

$$T(x) = x_1 T(e_1) + \cdots + x_n T(e_n).$$

So the whole transformation is known from the $n$ output vectors $T(e_j)$.

## Building the Standard Matrix

Place $T(e_j)$ in column $j$ of a matrix $A$. Then $T(x) = Ax$ for every $x$. For example, a rotation through angle $\theta$ sends $e_1$ to $(\cos\theta, \sin\theta)$ and $e_2$ to $(-\sin\theta, \cos\theta)$, so those two vectors are the columns of its matrix.

The same rule works for any basis. If $\mathcal{B}$ is a basis, the matrix of $T$ relative to $\mathcal{B}$ has the coordinate vectors of $T(b_j)$ as its columns.

## Matrices under a Change of Basis

Changing the basis changes the matrix but not the transformation. If $P$ converts $\mathcal{B}$-coordinates to standard coordinates, the matrix in the new basis is $P^{-1} A P$. Similar matrices represent the same linear map in different bases, so trace, determinant and eigenvalues are unchanged.

## Theorem (matrix of a linear map and similarity)

Let $B=(b_1,\dots,b_n)$ be a basis of $V$. The matrix of $T$ in that basis has $j$-th column equal to the coordinate vector of $T(b_j)$, and matrices of one operator in two bases are related by $[T]_{B'}=P^{-1}[T]_BP$ where $P$ has the $B'$ vectors as coordinate columns in $B$.

## Proof

Write $T(b_j)=\sum_i a_{ij}b_i$; then the coordinate vector of $T(\sum_j x_jb_j)=\sum_jx_jT(b_j)$ is $A x$ with $A=(a_{ij})$, so the matrix acts by multiplication on coordinates. If $P$ converts $B'$-coordinates to $B$-coordinates, then applying $T$ in $B'$ coordinates means converting, applying $A$, and converting back, which is $P^{-1}AP$.

## Worked example

Take $T(x,y)=(x+y,y)$ with the standard basis $B$.

**Step 1.** $T(1,0)=(1,0)$ and $T(0,1)=(1,1)$, so $[T]_B=\begin{pmatrix}1&1\\0&1\end{pmatrix}$.

**Step 2.** In the basis $B'=((1,1),(0,1))$, compute $T(1,1)=(2,1)=2(1,1)-(0,1)$ and $T(0,1)=(1,1)$.

**Step 3.** So $[T]_{B'}=\begin{pmatrix}2&1\\-1&0\end{pmatrix}$, and it is similar to $[T]_B$ with $P=\begin{pmatrix}1&0\\1&1\end{pmatrix}$.

**Answer.** $[T]_B=\begin{pmatrix}1&1\\0&1\end{pmatrix}$, $[T]_{B'}=\begin{pmatrix}2&1\\-1&0\end{pmatrix}$.

**Check.** Both have trace $2$ and determinant $1$, as similar matrices must.

### Common mistake

Writing the basis vectors as rows, or forgetting to invert $P$. The relation is $[T]_{B'}=P^{-1}[T]_BP$, not $P[T]_BP^{-1}$.
