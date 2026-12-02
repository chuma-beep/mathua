# Graph energy

Graph energy is the sum of the absolute values of the adjacency eigenvalues, a spectral measure of how far the graph is from being empty.

## The definition

The energy of a graph is \(E(G)=\sum_i|\lambda_i|\), where the sum runs over the adjacency eigenvalues. It is always nonnegative and equals zero only for the empty graph.

## Complete graphs

The complete graph \(K_n\) has eigenvalues \(n-1\) and \(-1\) with multiplicity \(n-1\), so its energy is \((n-1)+(n-1)=2(n-1)\).

## Bipartite graphs

A bipartite graph has a symmetric spectrum, so its energy is twice the sum of the positive eigenvalues. The complete bipartite graph \(K_{m,n}\) has energy \(2\sqrt{mn}\), which follows from its two nonzero eigenvalues \(\pm\sqrt{mn}\).

To check your understanding, list the eigenvalues, find the eigenvalues and use spectral symmetry.

Energy adds the eigenvalue magnitudes, so it counts spectral size without regard to sign.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (graph energy)

The energy of $G$ is $E(G)=\sum_i|\lambda_i|$ over the adjacency eigenvalues. For $K_n$, $E=2(n-1)$; for a $d$-regular bipartite graph the spectrum is symmetric about 0 and $E=2\sum_{\lambda_i>0}\lambda_i$.

## Proof

The adjacency matrix is symmetric, so its eigenvalues are real and the sum of absolute values is well defined. For $K_n$ the spectrum is $n-1$ once and $-1$ with multiplicity $n-1$, giving $(n-1)+(n-1)=2(n-1)$. For a bipartite graph the spectrum is symmetric because $A$ is similar to $-A$ by the diagonal matrix of bipartition signs, so the absolute values pair up.

## Worked example

**Step 1.** For $C_4$ the spectrum is $2,0,0,-2$.
**Step 2.** $E=2+0+0+2=4$.
**Step 3.** For $K_4$: $3+1+1+1=6=2(4-1)$.

**Answer.** $E(C_4)=4$ and $E(K_4)=6$.

**Check.** For $C_4$ the symmetry $2\leftrightarrow-2$ confirms bipartiteness, and $2\cdot2=4$.

### Common mistake

summing the eigenvalues instead of their absolute values, which gives the trace and is always zero for a loopless graph.
