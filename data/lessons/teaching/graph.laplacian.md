# The Laplacian Matrix

**Laplacian:** For a graph with degree matrix $D$ and adjacency matrix $A$, the Laplacian is $L = D - A$. Its diagonal entry $L_{ii}$ is the degree of vertex $i$.

## Degrees on the diagonal

The Laplacian has the vertex degrees on the diagonal, $-1$ in entry $(i,j)$ when $i$ and $j$ are adjacent, and 0 otherwise. Every row and column sums to zero, so the all-ones vector is an eigenvector with eigenvalue zero. The matrix is symmetric and positive semidefinite, because the quadratic form $x^{\top} L x$ equals the sum of $(x_i - x_j)^2$ over all edges. The name comes from the discrete analogue of the continuous Laplacian.

## Worked: zero eigenvalues

The multiplicity of the eigenvalue zero equals the number of connected components of the graph. If the graph is connected, only the all-ones vector lies in the kernel, so zero has multiplicity one. Two disjoint edges have two components, and the kernel is spanned by one indicator vector per component, so zero has multiplicity two and the Laplacian eigenvalues are 0, 0, 1, 1. Counting zero eigenvalues is therefore a matrix test for connectivity.

## Using the Laplacian

Writing the quadratic form as a sum over edges makes the Laplacian a bridge between linear algebra and graph structure. The matrix-tree theorem reads the number of spanning trees from a cofactor of $L$. Its second-smallest eigenvalue measures how well connected the graph is and controls the speed of random walks and the quality of spectral partitions, which is why the Laplacian appears in clustering and in the analysis of electrical networks.

## Theorem (the Laplacian and its null space)

For a graph $G$ with $n$ vertices let $L=D-A$, the diagonal degree matrix minus the adjacency matrix. Then $L$ is symmetric positive semidefinite, $L\mathbf 1=0$, and the nullity of $L$ equals the number of connected components of $G$.

## Proof

For any $x$, $x^{\mathsf T}Lx=\sum_{ij\sim}(x_i-x_j)^2\ge0$, so $L$ is positive semidefinite and vanishes exactly on vectors constant on each component. The row sums of $L$ are $\deg(i)-\deg(i)=0$, so $\mathbf 1$ lies in the kernel; a vector is in the kernel exactly when it is constant along every edge, that is constant on each component, giving nullity equal to the component count.

## Worked example

**Step 1.** For the path $P_3$ on vertices 1-2-3, $L=\begin{pmatrix}1&-1&0\\-1&2&-1\\0&-1&1\end{pmatrix}$.
**Step 2.** Row sums vanish, so $(1,1,1)$ is an eigenvector with eigenvalue 0.
**Step 3.** The remaining eigenvalues solve the $2\times2$ reduction: $3$ and $1$, so the spectrum is $0,1,3$.

**Answer.** Spectrum $\{0,1,3\}$ with nullity 1, matching the one component.

**Check.** At $x=(1,2,4)$ the edge differences are $1-2=-1$ and $2-4=-2$, so $x^{\mathsf T}Lx=1+4=5$. The same value comes from $Lx$: the rows give $1-2=-1$, $-1+4-4=-1$ and $-2+4=2$, so $x\cdot Lx=-1-2+8=5$.

### Common mistake

computing $D+A$ instead of $D-A$, which loses positive semidefiniteness.
