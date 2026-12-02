# Spectral clustering

## The Fiedler vector

Spectral clustering uses the eigenvectors of a graph Laplacian. The Fiedler vector is the eigenvector for the second-smallest eigenvalue. Its entries give a one-dimensional embedding of the vertices.

The sign of each entry suggests a cluster. Entries with the same sign tend to belong together. The magnitude measures how strongly a vertex belongs to its side.

## Signs and clusters

A simple spectral clustering assigns negative entries to one cluster and positive entries to the other. The number of sign changes across the graph indicates how mixed the partition is.

The sign rule is a heuristic. For more than two clusters, several eigenvectors are used and the signs are combined.

## Normalized cuts

The normalized cut compares the edges crossing a partition with the total edge volume of each side. A small normalized cut indicates a good separation.

The Fiedler vector approximates the minimum normalized cut. The approximation is why spectral clustering is fast but not always exact.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (spectral clustering uses the graph Laplacian eigenvectors)

For a similarity graph with Laplacian $L=D-W$, the $k$ smallest eigenvectors of the normalised Laplacian give an embedding in which $k$ well-separated clusters become nearly orthogonal directions; running k-means there separates non-convex clusters that k-means cannot.

## Proof

For a graph with $k$ disconnected components the Laplacian has eigenvalue 0 with multiplicity $k$, and the eigenvectors are the indicator vectors of the components. With weak connections the smallest eigenvalues are near zero and the eigenvectors are close to those indicators, so the embedding concentrates each component near a vertex of a simplex. K-means in that embedding then recovers the components.

## Worked example

**Step 1.** Two groups of three points with strong internal and weak external similarity.
**Step 2.** The second smallest eigenvalue of the normalised Laplacian is $0.02$, close to zero.
**Step 3.** Its eigenvector takes values near $+0.5$ on one group and $-0.5$ on the other.

**Answer.** the Fiedler vector separates the two clusters by sign.

**Check.** The near-zero eigenvalue is the signal: a genuinely disconnected graph would give exactly zero, and the small value measures the weakness of the cut.

### Common mistake

building the graph with a fixed $k$-nearest-neighbour rule on data with very different densities; the graph then connects the sparse region poorly and the embedding is misleading.
