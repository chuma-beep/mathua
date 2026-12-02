# The distance matrix

The distance matrix records shortest-path distances, and its spectrum carries global information about the graph.

## The matrix

The distance matrix \(D\) has entry \(d(i,j)\), the length of a shortest path. It is symmetric with zero diagonal, and it has size \(n\times n\).

## Path sums

For a path on \(n\) vertices, the sum of all distances is \(n(n^2-1)/6\). The average distance is that sum divided by \(\binom{n}{2}\), which grows linearly with \(n\).

## Diameter and radius

The largest entry is the diameter and the smallest positive row maximum is the radius. The distance matrix determines both, while the adjacency matrix does not determine the distance matrix in general.

To check your understanding, index the rows by vertices, sum the distances on a path and take the largest entry.

Distances summarise the whole graph, and their sums and extremes are the first invariants to read.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the distance matrix)

The distance matrix $D_G$ has $(i,j)$ entry the length of a shortest path. For a tree on $n$ vertices, the distance matrix satisfies $D_G=-2L^{+}+\text{row and column constants}$, and the number of spanning trees is recovered from the Laplacian rather than from $D_G$; in general $D_G$ is symmetric with zero diagonal and entries bounded by the diameter.

## Proof

Every entry is a shortest-path length, hence symmetric and zero exactly on the diagonal. The stated tree identity follows from the fact that for trees the vector of squared distances from a root is affine in the Laplacian pseudoinverse: writing $d(i,j)=h_i+h_j-2h_{\mathrm{lca}}$ and using that the Green function of a tree is the Laplacian pseudoinverse gives the formula.

## Worked example

**Step 1.** For $P_4$ with vertices $1,2,3,4$ the distance matrix is
$$\begin{pmatrix}0&1&2&3\\1&0&1&2\\2&1&0&1\\3&2&1&0\end{pmatrix}.$$
**Step 2.** The diameter, its largest entry, is 3.
**Step 3.** The Wiener index is half the sum of all entries: the row sums are $6,4,4,6$, totalling $20$, so the index is $10$.

**Answer.** Diameter 3 and Wiener index 10 for $P_4$.

**Check.** Sum of the first row is $0+1+2+3=6$; summing all rows gives 20 and halving gives 10, matching the three unordered pairs at distance 2 and the three at distance 1 and one at distance 3.

### Common mistake

reading distances from the adjacency matrix instead of taking powers; $A^k$ counts walks of length $k$, and the smallest $k$ with a nonzero entry gives the distance.
