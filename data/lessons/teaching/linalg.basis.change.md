# Coordinates and Change of Basis

**Coordinates:** Once a basis $B = (b_1, \dots, b_n)$ of $V$ is fixed, every vector has a unique list of coefficients: $v = c_1 b_1 + \cdots + c_n b_n$. That list is the coordinate vector $[v]_B$, and it depends on the basis even though $v$ does not.

## Coordinates depend on the basis

In the standard basis of $\mathbb{R}^2$, the vector $(3,5)$ is simply $(3,5)$. In the basis $(1,1)$ and $(1,-1)$ the same vector is $4(1,1) - 1(1,-1)$, so its coordinates are $(4,-1)$. The vector has not moved; the description has.

## Worked: solving for coordinates

1. Write $(3,5) = a(1,1) + b(1,-1)$.
2. This gives the system $a + b = 3$ and $a - b = 5$.
3. Solving gives $a = 4$ and $b = -1$, so the coordinates are $(4,-1)$.

Each coordinate problem is a linear system whose matrix has the basis vectors as columns.

## The change-of-basis matrix

Put the new basis vectors as the columns of a matrix $P$. Then $P[v]_B = v$, so $[v]_B = P^{-1} v$: the change-of-basis matrix is $P^{-1}$. Changing from one nonstandard basis to another composes two such maps. The determinant of $P$ must be nonzero, which is exactly the statement that the new vectors form a basis.

## Theorem (change of basis)

Let $B$ and $B'$ be bases with $B'$ vectors written in $B$-coordinates as columns of $P$. Then for every vector $v$, $[v]_B=P[v]_{B'}$, so coordinates transform by $P^{-1}$ in the other direction.

## Proof

Write $B'=\{w_1,\dots,w_n\}$ and $P=[\,[w_1]_B\,\cdots\,[w_n]_B\,]$. If $v=\sum_j c_jw_j$ with $c=[v]_{B'}$, then applying the coordinate map (which is linear) gives $[v]_B=\sum_jc_j[w_j]_B=Pc$. Since $B'$ is a basis, $P$ is invertible, so the correspondence is a bijection and $[v]_{B'}=P^{-1}[v]_B$.

## Worked example

In $\mathbb R^2$ take $B=\{(1,0),(0,1)\}$ and $B'=\{(1,1),(1,-1)\}$, $v=(3,1)$.

**Step 1.** $P=\begin{pmatrix}1&1\\1&-1\end{pmatrix}$.

**Step 2.** Solve $Pc=(3,1)$: from $c_1+c_2=3$ and $c_1-c_2=1$, $c_1=2$, $c_2=1$.

**Step 3.** Indeed $2(1,1)+1(1,-1)=(3,1)$.

**Answer.** $[v]_{B'}=(2,1)$.

**Check.** $P^{-1}=\frac{1}{-2}\begin{pmatrix}-1&-1\\-1&1\end{pmatrix}=\begin{pmatrix}1/2&1/2\\1/2&-1/2\end{pmatrix}$, and applying it to $(3,1)$ gives $(2,1)$.

### Common mistake

Using $P$ in place of $P^{-1}$. Which matrix applies depends on which coordinates the columns are written in.
