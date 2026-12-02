# The push-relabel algorithm

Push-relabel works with a preflow that may violate conservation, and repairs it with local push and relabel operations.

## Preflow and labels

The algorithm saturates every edge out of the source, then maintains a height label on each vertex. Flow may enter a vertex faster than it leaves, so conservation is temporarily violated.

## Push and relabel

A push sends flow along an edge to a vertex one level lower. When no such edge exists, a relabel raises the vertex above its lowest neighbour, and the excess eventually returns to the source or reaches the sink.

## The complexity

Each vertex is relabelled at most \(2V-1\) times, and the naive implementation runs in \(O(V^2E)\). The highest-label selection rule and the gap heuristic make it fast in practice.

To check your understanding, saturate the source edges, push downhill and bound the relabels.

Relax conservation into a preflow, then repair it with pushes that follow a height function.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the push-relabel method)

Maintaining a preflow (conservation violated only by excess at vertices) and a labelling $h$ with $h(s)=n$, $h(t)=0$ and $h(u)\le h(v)+1$ for every residual edge $u\to v$, the operations push and relabel terminate with a maximum flow in $O(n^2m)$ time.

## Proof

The labelling invariant makes $h$ a lower bound on the residual distance to $t$, so no excess can reach $t$ unless a residual path exists, and when the algorithm stops every vertex other than $s$ and $t$ has zero excess while $t$ is unreachable from $s$ in the residual network, which by max-flow min-cut means the flow is maximum. Termination follows from the bound on relabels and saturating pushes.

## Worked example

**Step 1.** Path $s\to a\to t$ with capacities 2 and 1, and $s\to b\to t$ with capacities 1 and 2.
**Step 2.** Saturate both edges out of $s$, giving excess 2 at $a$ and 1 at $b$, with labels $h(s)=3$, $h(a)=h(b)=1$, $h(t)=0$.
**Step 3.** Push 1 from $a$ to $t$, relabel $a$ to 2, push the remaining unit $a\to b$, then $b\to t$.

**Answer.** Maximum flow 2, reached without any augmenting path search.

**Check.** The final preflow has zero excess at every interior vertex and the residual network has no $s$-$t$ path, matching the cut $\{s,a\}$ of capacity $1+1=2$.

### Common mistake

allowing a push to a vertex of equal label; the invariant needs $h(u)=h(v)+1$ for a push along $u	o v$.
