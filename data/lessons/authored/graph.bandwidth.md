# Graph bandwidth

Bandwidth is the smallest stretch of any edge under a linear layout of the vertices.

## The definition

Bandwidth is the minimum over vertex orderings of the largest difference between the positions of an edge's endpoints. Equivalently, every window of \(b+1\) consecutive positions is a vertex separator of the graph.

## Values

A path has bandwidth one, a cycle has bandwidth two and the complete graph \(K_n\) has bandwidth \(n-1\). A star with \(n\) leaves has bandwidth \(\lceil n/2\rceil\).

## Relation to pathwidth

Bandwidth is at least the pathwidth and at most a constant times it. Both measure how close the graph is to a path, but bandwidth fixes the vertex order more rigidly.

To check your understanding, order the vertices, lay out a path and compare the two parameters.

Bandwidth measures the longest edge in the best linear layout, and that single number controls many layout costs.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (bandwidth and pathwidth)

The bandwidth of $G$ is the minimum over labelings of the largest label difference across an edge; it satisfies $\mathrm{bw}(G)\ge\lceil(\Delta+1)/2\rceil$ and $\mathrm{bw}(P_n)=1$, $\mathrm{bw}(K_n)=n-1$, and bandwidth at most $k$ implies pathwidth at most $k$.

## Proof

In any labeling the neighbours of a maximum-degree vertex occupy distinct labels, so the largest gap from its own label is at least $\lceil\Delta/2\rceil$, giving the bound after accounting for the vertex itself. For pathwidth, a labeling of bandwidth $k$ yields a path decomposition whose bags are windows of $k+1$ consecutive labels, which cover every edge.

## Worked example

**Step 1.** $C_n$ has bandwidth 2 for $n\ge3$: label around the cycle 1 to $n$; two edges wrap, the worst difference $n-1$.
**Step 2.** Labeling alternately gives the worst difference 2 for the wrap edges when $n$ is even.
**Step 3.** The bound $\lceil3/2\rceil=2$ is attained.

**Answer.** $\mathrm{bw}(C_n)=2$.

**Check.** Alternating labels $1,3,5,\dots,6,4,2$ around an even cycle make every edge differ by at most 2.

### Common mistake

using the vertex count as an upper bound without constructing a labeling; the alternating construction is what attains 2.
