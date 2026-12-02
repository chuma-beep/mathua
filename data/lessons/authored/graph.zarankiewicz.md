# The Zarankiewicz problem

The Zarankiewicz problem asks for the most edges in a bipartite graph with no complete bipartite subgraph of fixed size. The \(K_{2,2}\) case forbids a four-cycle.

## The forbidden subgraph

A \(K_{s,t}\)-free bipartite graph may contain no \(s\) vertices on one side and \(t\) on the other that are all adjacent. For \(s=t=2\) the forbidden pattern is a cycle of length four.

## The Reiman bound

The number of edges in a \(K_{2,2}\)-free graph on \(n\) vertices is at most \(\frac{n}{4}\left(1+\sqrt{4n-3}\right)\). The bound comes from counting length-two paths and applying convexity.

## Counting four-cycles

The complete bipartite graph \(K_{n,n}\) contains \(\binom{n}{2}^2\) four-cycles, one for each pair of vertices on each side. Removing edges destroys cycles, and the extremal count sits well below the complete graph.

To check your understanding, draw the forbidden \(K_{s,t}\), count length-two paths and choose two vertices on each side.

The Zarankiewicz problem measures how many edges a bipartite graph can carry before a fixed complete bipartite pattern appears.

## Theorem (the Zarankiewicz problem)

The maximum number $z(m,n;s,t)$ of ones in an $m\times n$ zero-one matrix with no all-one $s\times t$ submatrix satisfies $z(m,n;s,t)\le(t-1)^{1/s}(n-s+1)m^{1-1/s}+(s-1)n$; in particular a $K_{2,2}$-free bipartite graph on $n+n$ vertices has $O(n^{3/2})$ edges.

## Proof

Count pairs consisting of a row and an $s$-subset of its ones: there are $\sum_i\binom{d_i}{s}$ of them, and each $s$-subset of columns lies in at most $t-1$ rows, otherwise an $s\times t$ all-one submatrix appears. Hence $\sum_i\binom{d_i}{s}\le(t-1)\binom ns$, and convexity of the binomial lower-bounds the left side by $m\binom{\bar d}{s}$, which gives the stated inequality after rearrangement.

## Worked example

**Step 1.** $s=t=2$, $m=n$: no $K_{2,2}$ means any two rows share at most one column of ones.
**Step 2.** Each row of degree $d$ contributes $\binom d2$ pairs, and each column pair lies in at most one row, so $\sum\binom{d_i}{2}\le\binom n2$.
**Step 3.** With $m=n$ rows of equal degree $d$: $n\cdot d(d-1)/2\le n(n-1)/2$, giving $d\approx\sqrt n$ and total edges $n^{3/2}$.

**Answer.** $O(n^{3/2})$ edges for $K_{2,2}$-free bipartite graphs.

**Check.** The projective plane of order $q$ gives a $K_{2,2}$-free incidence graph with $q^2+q+1$ points and lines of degree $q+1$, matching the $n^{3/2}$ order.

### Common mistake

using the Turan bound for bipartite forbidden graphs; complete bipartite graphs are triangle-free, so Turan gives no information.
