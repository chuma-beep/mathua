# Closed walks and eigenvalues

The trace of a power of the adjacency matrix counts closed walks, which links walk counts to the spectrum.

## The identity

The number of closed walks of length \(k\) equals \(\sum_i \lambda_i^k\), the trace of \(A^k\). Every closed walk contributes to a diagonal entry of the power.

## Small lengths

For \(k=2\) the count is \(2m\), twice the number of edges. For \(k=3\) the count is six times the number of triangles, because each triangle supports six starting points and directions.

## Open walks

The number of walks of length \(k\) from vertex \(i\) to vertex \(j\) is the \((i,j)\) entry of \(A^k\). A single step reaches the neighbours, and two steps count the length-two paths through common neighbours.

To check your understanding, raise the adjacency matrix, count length-two closed walks and read a matrix entry.

Powers of the adjacency matrix count walks, and their traces count the closed ones through the eigenvalues.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (closed walks and the trace)

The number of closed walks of length $k$ from $v$ to $v$ is $(A^k)_{vv}$, so the total number of closed walks of length $k$ is $\mathrm{tr}(A^k)$, which equals $\sum_i\lambda_i^k$; in particular $\mathrm{tr}(A^2)=2m$ and $\mathrm{tr}(A^3)=6t$ where $t$ is the number of triangles.

## Proof

A closed walk of length $k$ from $v$ is a sequence of $k$ adjacent steps returning to $v$, which is exactly a product of $k$ matrix entries counted by $(A^k)_{vv}$. Summing over $v$ gives the trace, and diagonalising $A$ gives $\mathrm{tr}(A^k)=\sum\lambda_i^k$. For $k=2$ each edge contributes two walks, and for $k=3$ each triangle contributes six, one per starting vertex and direction.

## Worked example

**Step 1.** $K_3$ has eigenvalues $2,-1,-1$.
**Step 2.** $\mathrm{tr}(A^3)=8-1-1=6$, and there is one triangle, so $6\cdot1=6$.
**Step 3.** $\mathrm{tr}(A^2)=4+1+1=6=2m$ with $m=3$.

**Answer.** Six closed walks of length 3 in the triangle, consistent with three starting vertices and two directions.

**Check.** $A^3$ has all entries 2, so its diagonal entries sum to 6, matching the trace computation.

### Common mistake

counting closed walks as paths; a closed walk may repeat vertices, and only the length-2 and length-3 cases coincide with edges and triangles.
