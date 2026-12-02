# The Adjacency Matrix

**Adjacency matrix:** For a simple graph on $n$ vertices, the adjacency matrix $A$ is the $n \times n$ matrix with $A_{ij} = 1$ when $i$ and $j$ are adjacent and $A_{ij} = 0$ otherwise.

## From graph to matrix

The matrix is symmetric with zero diagonal, and the sum of row $i$ is the degree of vertex $i$. A loopless undirected graph and its adjacency matrix carry the same information, so every graph property can be read from the matrix. For a multigraph the entries count edges, and for a weighted graph they hold the weights. Powers of $A$ count walks.

## Worked: walks of length two

The $(i,j)$ entry of $A^2$ counts the walks of length two from $i$ to $j$. In the cycle $C_4$ with vertices 1, 2, 3, 4 in order, $(A^2)_{11} = 2$, from the walks $1-2-1$ and $1-4-1$, and $(A^2)_{13} = 2$, from $1-2-3$ and $1-4-3$. The diagonal entry $(A^2)_{ii}$ equals the degree of $i$, because each neighbour gives one closed walk of length two.

## What the spectrum sees

The eigenvalues of $A$ are the spectrum of the graph, and they encode structure. The number of closed walks of length $k$ is the sum of the $k$-th powers of the eigenvalues. A graph is bipartite exactly when its spectrum is symmetric about zero, so a connected graph is bipartite when its smallest eigenvalue is $-\rho$. Cospectral graphs share the spectrum but may not be isomorphic, which is why the spectrum alone does not determine a graph.

## Theorem (powers of the adjacency matrix count walks)

For a loopless graph $G$ on $n$ vertices with adjacency matrix $A$, the entry $(A^k)_{ij}$ equals the number of walks of length $k$ from $i$ to $j$, and the sum of row $i$ of $A$ is the degree of vertex $i$.

## Proof

Induction on $k$. For $k=1$ the entry is 1 exactly when there is an edge, which is a walk of length one. Assume the claim for $k$. A walk of length $k+1$ from $i$ to $j$ consists of a walk of length $k$ from $i$ to some $h$ followed by the edge $hj$, so the count is $\sum_h (A^k)_{ih}A_{hj}=(A^{k+1})_{ij}$ by the definition of matrix multiplication. Row sums give degrees because each edge at $i$ contributes a single 1 in row $i$.

## Worked example

**Step 1.** For the path $1-2-3$ the matrix is $A=\begin{pmatrix}0&1&0\\1&0&1\\0&1&0\end{pmatrix}$.

**Step 2.** $A^2=\begin{pmatrix}1&0&1\\0&2&0\\1&0&1\end{pmatrix}$, so there is one walk of length two from 1 to 3, namely $1-2-3$.

**Step 3.** $A^3=\begin{pmatrix}0&2&0\\2&0&2\\0&2&0\end{pmatrix}$, so there are two walks of length three from 1 to 2: $1-2-1-2$ and $1-2-3-2$.

**Answer.** $(A^2)_{13}=1$ and $(A^3)_{12}=2$; row sums of $A$ are $(1,2,1)$, the degrees.

**Check.** The row sums are $1+2+1=4=2m$ with $m=2$ edges, as the handshake identity requires.

### Common mistake

reading $A^2$ as counting paths rather than walks: $1-2-3$ and $1-2-3-2-3$ are different walks but a walk may repeat vertices.
