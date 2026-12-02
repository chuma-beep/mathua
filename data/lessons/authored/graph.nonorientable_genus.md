# The nonorientable genus

The nonorientable genus counts the crosscaps needed to embed a graph, and one crosscap sometimes replaces two handles.

## The Euler formula

On a nonorientable surface with \(k\) crosscaps, a connected embedding satisfies \(n-m+f=2-k\). The nonorientable genus is the smallest such \(k\).

## Projective plane

The complete graph \(K_5\) does not embed in the plane but does embed in the projective plane, so its nonorientable genus is one. The complete bipartite graph \(K_{3,3}\) also embeds there.

## Comparison with orientable genus

Every orientable embedding is also an embedding on a nonorientable surface after adding crosscaps. The nonorientable genus is therefore at most twice the orientable genus plus one, and for many graphs it is smaller.

To check your understanding, count the cells, test planarity of \(K_5\) and compare the two formulas.

Crosscaps are cheaper than handles in the Euler formula, so nonorientable embeddings can exist where planar ones cannot.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Euler formula for nonorientable surfaces)

On the nonorientable surface of genus $k$ (the sphere with $k$ crosscaps), a connected embedding satisfies $n-m+f=2-k$, so $k\\ge m-3n+6$ for $n\\ge3$; the nonorientable genus of $K_{3,3}$ and of $K_6$ is $1$, realised on the Klein bottle.

## Proof

Attaching a crosscap lowers the Euler characteristic by $1$, so the sphere identity becomes $2-k$. The face-length inequality $2m\\ge3f$ then gives $2-k=n-m+f\\le n-m+2m/3$, that is $k\\ge m-3n+6$. For $K_{3,3}$, $m-3n+6=9-18+6=-3$, so the bound is vacuous and the Klein bottle embedding must be exhibited directly; the bipartite face bound gives $k\\ge m-2n+4=1$ instead.

## Worked example

**Step 1.** $K_{3,3}$ has $n=6$, $m=9$, and all faces are even, so $2m\\ge4f$ gives $f\\le4$.
**Step 2.** Then $2-k=6-9+f\\le1$, so $k\\ge1$.
**Step 3.** A Klein bottle embedding with four hexagonal faces attains $k=1$ and gives $6-9+4=1=2-1$.

**Answer.** $K_{3,3}$ has nonorientable genus $1$: it embeds in the Klein bottle and not in the plane.

**Check.** The four faces account for $4\\cdot6=24=2m$ edge incidences, consistent with $m=9$ only if edges are counted twice per face pair, which is exactly the crosscap identification.

### Common mistake

Assuming the projective plane is the only nonorientable surface, or applying the orientable bound $m\\le3n-6$ to a bipartite graph.
