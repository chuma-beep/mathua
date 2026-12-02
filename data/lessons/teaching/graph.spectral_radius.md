# The Spectral Radius

**Spectral radius:** The spectral radius of a graph is the largest absolute value of an eigenvalue of its adjacency matrix. For a connected graph this is the largest eigenvalue itself.

## The largest eigenvalue

The spectral radius $\rho$ is at least the average degree and at most the maximum degree, by the Perron-Frobenius theorem for nonnegative matrices. When the graph is connected, the eigenvector for $\rho$ can be chosen with all entries positive, and $\rho$ is a simple eigenvalue. The spectral radius therefore measures the long-run growth of walks: the number of walks of length $k$ grows like $\rho^k$.

## Worked: regular graphs

A $d$-regular graph has the all-ones vector as an eigenvector with eigenvalue $d$, and every other eigenvalue is at most $d$ in absolute value, so the spectral radius is exactly $d$. This settles many families at once: $K_n$ is $(n-1)$-regular with spectral radius $n - 1$, every cycle $C_n$ is 2-regular with spectral radius two, and the Petersen graph is 3-regular with spectral radius three. The complete bipartite graph $K_{4,4}$ is 4-regular, so its spectral radius is four.

## Perron-Frobenius and bounds

Equality in $\rho \ge$ average degree holds precisely for a regular component, and $\rho = $ maximum degree holds precisely when the component with the maximum degree is regular. The spectral radius controls mixing and expansion: a small gap between $\rho$ and the second eigenvalue means a well-mixed graph, and this is the adjacency-matrix counterpart of the Laplacian's algebraic connectivity.

## Theorem (the spectral radius and Perron-Frobenius)

For a connected graph the largest eigenvalue $\rho$ of $A$ is simple, has a positive eigenvector, and satisfies $\bar d\le\rho\le\Delta$ with $\rho=\Delta$ if and only if the graph is regular; for $K_n$, $\rho=n-1$.

## Proof

Perron-Frobenius applied to the nonnegative irreducible matrix $A$ gives simplicity and a positive eigenvector. For the bounds, let $x$ be that eigenvector and pick a vertex $i$ where $x_i$ is maximal: $\rho x_i=\sum_{j\sim i}x_j\le d_ix_i\le\Delta x_i$, giving $\rho\le\Delta$; averaging the same identity against $x$ weighted by degree gives $\bar d\le\rho$. Equality throughout forces every neighbour of a maximal vertex to share its value and every degree to be $\Delta$, which propagates to regularity.

## Worked example

**Step 1.** For the star $K_{1,4}$, $\Delta=4$ and $\bar d=2(4)/5=1.6$.
**Step 2.** The spectrum is $\pm2$ and 0 with multiplicity 3, so $\rho=2=\sqrt4$.
**Step 3.** Since $\rho<\Delta=4$, the star is not regular.

**Answer.** $\rho=2$ for $K_{1,4}$, strictly between $\bar d=1.6$ and $\Delta=4$.

**Check.** The positive eigenvector is $(2,1,1,1,1)$ up to scale: applying $A$ gives $(4,2,2,2,2)=2\cdot(2,1,1,1,1)$.

### Common mistake

using $n-1$ as the spectral radius of every graph on $n$ vertices; that value is attained only by the complete graph.
