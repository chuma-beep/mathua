# The normalized Laplacian

The normalized Laplacian divides the Laplacian by the degrees, which makes its spectrum comparable across graphs of different size.

## The definition

The normalized Laplacian is \(\mathcal{L}=I-D^{-1/2}AD^{-1/2}\) for a graph with no isolated vertices. Its entries are one on the diagonal, \(-1/\sqrt{d_i d_j}\) across an edge and zero elsewhere.

## The spectrum

The eigenvalues lie in \([0,2]\), and the number of zero eigenvalues equals the number of connected components. The trace is \(n\), the number of vertices.

## Comparison

For a \(d\)-regular graph, \(\mathcal{L}=L/d\), so the normalized spectrum is the ordinary Laplacian spectrum scaled by \(d\). The complete graph \(K_n\) has eigenvalues zero and \(n/(n-1)\) with multiplicity \(n-1\).

To check your understanding, invert the square-root degrees, bound the eigenvalues and scale a regular graph.

Normalizing by degree puts every graph on the same spectral scale without changing the component count.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the normalised Laplacian has spectrum in [0,2])

For a graph with no isolated vertices, $\mathcal L=I-D^{-1/2}AD^{-1/2}$ is symmetric, positive semidefinite, has eigenvalue 0 with eigenvector $D^{1/2}\mathbf 1$, and every eigenvalue lies in $[0,2]$.

## Proof

Writing $\mathcal L=D^{-1/2}LD^{-1/2}$ exhibits it as a congruence of the Laplacian, so it is positive semidefinite with the same rank $n-c$. For the upper bound, $I-\mathcal L=D^{-1/2}AD^{-1/2}$ has $2I-\mathcal L=D^{-1/2}(D+A)D^{-1/2}$, and $D+A$ is positive semidefinite because $x^{\mathsf T}(D+A)x=\sum_i d_ix_i^2+2\sum_{ij\sim}x_ix_j=\sum_{ij\sim}(x_i+x_j)^2\ge0$; hence $\lambda\le2$.

## Worked example

**Step 1.** For $C_4$ every degree is 2, so $\mathcal L=I-\tfrac12A$.
**Step 2.** The eigenvalues of $A$ are $2,0,-2,0$, so those of $\mathcal L$ are $0,1,2,1$.
**Step 3.** All lie in $[0,2]$, with 0 of multiplicity one and 2 of multiplicity one, the bipartite extreme.

**Answer.** Spectrum $\{0,1,1,2\}$ for $C_4$.

**Check.** The eigenvector for 0 is $D^{1/2}\mathbf 1=(1,1,1,1)$, which $\mathcal L$ kills since $I$ and $D^{-1/2}AD^{-1/2}$ agree on the all-ones vector for a regular graph.

### Common mistake

assuming an isolated vertex can be normalised; division by a zero degree is undefined and the definition needs the graph to have no isolated vertices.
