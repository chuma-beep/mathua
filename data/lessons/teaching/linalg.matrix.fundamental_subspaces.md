# The Four Fundamental Subspaces

Every matrix $A$ with $m$ rows and $n$ columns determines four subspaces. Two live in $\mathbb{R}^n$ and two live in $\mathbb{R}^m$. Their dimensions are fixed by the rank, so they describe a matrix more completely than its entries do.

## Column Space and Null Space

The column space is the span of the columns of $A$. It consists of every vector $b$ for which $Ax = b$ has a solution, and its dimension is the rank $r$.

The null space is the set of vectors $x$ with $Ax = 0$. Its dimension is the nullity $n - r$. Row reduction identifies the pivot columns, which form a basis of the column space, and the free variables, which parameterise the null space.

## Row Space and Left Null Space

The row space is the span of the rows of $A$. Row operations do not change it, so the nonzero rows of an echelon form give a basis. Its dimension is also $r$.

The left null space is the set of vectors $y$ with $A^T y = 0$. It is the null space of $A^T$, so its dimension is $m - r$. It records the linear dependencies among the rows of $A$.

## Dimensions of the Four Subspaces

The four dimensions are $r$, $n - r$, $r$ and $m - r$. The column space and row space have the same dimension, the rank. The null space and left null space measure the freedom in the domain and the redundancy in the codomain.

## Theorem (the four fundamental subspaces)

For an $m\times n$ matrix $A$ of rank $r$: $\dim C(A)=r$, $\dim N(A)=n-r$, $\dim C(A^{\mathsf T})=r$, $\dim N(A^{\mathsf T})=m-r$, with $N(A)=C(A^{\mathsf T})^{\perp}$ and $N(A^{\mathsf T})=C(A)^{\perp}$.

## Proof

The rank is the number of pivots after row reduction, which is the dimension of the column space of the reduced form and equals the number of independent columns. Rank–nullity follows from the map $x\mapsto Ax$: the image has dimension $r$, and the fibre over each image point is a coset of the kernel, so $n=r+\dim N(A)$. Orthogonality: if $y=Ax$ and $z\in N(A^{\mathsf T})$ then $z^{\mathsf T}y=z^{\mathsf T}Ax=(A^{\mathsf T}z)^{\mathsf T}x=0$; the dimension count then makes the inclusion an equality.

## Worked example

Take $A=\begin{pmatrix}1&2&3\\2&4&6\end{pmatrix}$.

**Step 1.** The second row is twice the first, so $r=1$.

**Step 2.** $C(A)=\operatorname{span}\{(1,2)\}$ and $C(A^{\mathsf T})=\operatorname{span}\{(1,2,3)\}$.

**Step 3.** $N(A)$ has dimension $3-1=2$, spanned by $(-2,1,0)$ and $(-3,0,1)$; $N(A^{\mathsf T})$ has dimension $2-1=1$, spanned by $(-2,1)$ since $(1,2)\cdot(-2,1)=0$.

**Answer.** Dimensions $1,2,1,1$ summing correctly.

**Check.** $A(-2,1,0)^{\mathsf T}=(-2+2,\,-4+4)=(0,0)$.

### Common mistake

Confusing the column space of $A$ with that of $A^{\mathsf T}$; they live in different spaces and have different dimensions when $m\neq n$.
