# Algebraic Connectivity

**Algebraic connectivity:** The algebraic connectivity of a connected graph is the second-smallest eigenvalue $\lambda_2$ of its Laplacian. The smallest eigenvalue is always zero.

## The second-smallest eigenvalue

Because the Laplacian is positive semidefinite, its eigenvalues can be ordered $0 = \lambda_1 \le \lambda_2 \le \cdots \le \lambda_n$. The graph is connected exactly when $\lambda_2 > 0$, and the size of $\lambda_2$ measures how hard it is to cut the graph into two large pieces. A small $\lambda_2$ means a bottleneck: two dense regions joined by few edges.

## Worked: the cycle C_6

For the cycle $C_n$ the Laplacian eigenvalues are $2 - 2\cos(2\pi k/n)$ for $k = 0, \dots, n-1$. The second one, at $k = 1$, is $2 - 2\cos(2\pi/n)$. At $n = 6$ this is $2 - 2\cos(\pi/3) = 2 - 1 = 1$, and at $n = 4$ it is $2 - 2\cos(\pi/2) = 2$. A long cycle has small algebraic connectivity, because it can be cut in half by removing two edges.

## Connectivity and expansion

Several families have known values: the complete graph $K_n$ has $\lambda_2 = n$, the complete bipartite graph $K_{a,b}$ has $\lambda_2 = \min(a,b)$, and a star on at least two vertices has $\lambda_2 = 1$. The vector for $\lambda_2$, called the Fiedler vector, gives a near-optimal partition of the vertices into two parts with few crossing edges, which is the basis of spectral clustering.

## Theorem (algebraic connectivity and the Fiedler vector)

The second smallest Laplacian eigenvalue $\lambda_2$ vanishes exactly when the graph is disconnected, and otherwise satisfies $\lambda_2\le n/(n-1)\cdot\min_i d_i$ with equality for $K_n$; the eigenvector for $\lambda_2$ (the Fiedler vector) is orthogonal to $\mathbf 1$ and its sign pattern splits the graph into two parts.

## Proof

The variational characterisation $\lambda_2=\min\{x^{\mathsf T}Lx/\|x\|^2: x\perp\mathbf 1\}$ shows positivity exactly when the only kernel vectors are constants, that is when the graph is connected. The upper bound follows by testing the vector with one entry $n-1$ and the rest $-1$, whose Rayleigh quotient is $n\sum_i d_i/((n-1)n)=\bar d\cdot n/(n-1)$, giving $\lambda_2\le\bar d\,n/(n-1)$ and hence the stated bound via $\bar d\le\min$ for the extremal case.

## Worked example

**Step 1.** For $K_n$, $L=nI-J$, whose eigenvalues are $0$ and $n$ with multiplicity $n-1$.
**Step 2.** So $\lambda_2=n=\frac{n}{n-1}(n-1)$.
**Step 3.** For $P_n$ instead, $\lambda_2=2-2\cos(\pi/n)$, which is about $\pi^2/n^2$, far below the bound.

**Answer.** $\lambda_2=n$ for $K_n$ and about $\pi^2/n^2$ for the path.

**Check.** For $P_4$: $2-2\cos(\pi/4)=2-1.4142=0.5858$, and the Fiedler vector alternates slowly along the path, splitting it near the middle.

### Common mistake

reading $\lambda_2$ as the edge connectivity; it bounds connectivity from below but is not equal to it in general.
