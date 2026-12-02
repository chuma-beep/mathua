# The incidence matrix

The incidence matrix records which vertex meets which edge, and its Gram matrix recovers the Laplacian.

## The matrix

For a graph with \(n\) vertices and \(m\) edges, the incidence matrix \(B\) has size \(n\times m\). An entry is one when the vertex is an endpoint of the edge and zero otherwise.

## The Gram matrix

The product \(BB^{T}\) equals \(D+A\), where \(D\) is the degree matrix and \(A\) the adjacency matrix. This identity is the reason the Laplacian \(D-A\) has a signed incidence version.

## Rank and components

For a connected graph the incidence matrix has rank \(n-1\) over the reals. In general the rank is \(n-c\), where \(c\) is the number of connected components, and the null space records component indicators.

To check your understanding, size the matrix, multiply the incidence matrix and count the components.

Incidence ties edges to vertices, and multiplying by its transpose rebuilds the degree and adjacency data.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the oriented incidence matrix gives the Laplacian)

Orient every edge arbitrarily and let $B$ be the $n\times m$ matrix with $B_{ve}=+1$ if $v$ is the tail of $e$, $-1$ if $v$ is the head, and 0 otherwise. Then $BB^{\mathsf T}=D-A$, the Laplacian, and over $\mathbb R$ the rank of $B$ is $n-c$, where $c$ is the number of components.

## Proof

The $(u,v)$ entry of $BB^{\mathsf T}$ is $\sum_e B_{ue}B_{ve}$. When $u=v$ each incident edge contributes $(\pm1)^2=1$, giving $\deg(u)$. When $u\neq v$ only the edge $uv$ can contribute, and it contributes $+1\cdot(-1)=-1$. Hence $BB^{\mathsf T}=D-A$. For the rank, $Bx=0$ means $x_u=x_v$ across every edge, so $x$ is constant on each component; the kernel therefore has dimension $c$ and the rank is $n-c$.

## Worked example

**Step 1.** For the triangle $1\to2$, $2\to3$, $3\to1$ the matrix is $B=\begin{pmatrix}-1&0&1\\1&-1&0\\0&1&-1\end{pmatrix}$.

**Step 2.** $BB^{\mathsf T}=\begin{pmatrix}2&-1&-1\\-1&2&-1\\-1&-1&2\end{pmatrix}$, which is $D-A$ with $D=2I$ and $A$ the cycle adjacency.

**Step 3.** Its rank is 2, equal to $n-c=3-1$.

**Answer.** $BB^{\mathsf T}=D-A$ and $\operatorname{rank}B=2$.

**Check.** Every row of $B$ sums to zero, so the constant vector lies in the kernel, consistent with rank $n-c$.

### Common mistake

forgetting the orientation signs, which turns $D-A$ into $D+A$ and loses the zero row sums.
