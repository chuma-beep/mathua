# Turán's Theorem

**Turán's theorem:** Among all graphs on $n$ vertices that contain no $K_{r+1}$, the maximum number of edges is attained by the complete balanced $r$-partite graph $T_r(n)$.

## The Turán graph

The Turán graph $T_r(n)$ has its $n$ vertices split into $r$ parts that are as equal as possible, with every pair in different parts joined. It contains no $K_{r+1}$, because a clique can use at most one vertex from each part. Its edge count is $\lfloor (1 - 1/r) n^2 / 2 \rfloor$. When $r = 2$ this is Mantel's theorem: the triangle-free extremal graph is the balanced complete bipartite graph.

## Worked: K_4-free on six vertices

Take $r = 3$ and $n = 6$. The three parts each have size two, and every pair in different parts is joined, giving $3 \cdot (2 \cdot 2) = 12$ edges. The graph has no $K_4$, because four mutually adjacent vertices would need four different parts and only three exist. The bound formula agrees: $\lfloor (1 - 1/3) \cdot 36 / 2 \rfloor = \lfloor 12 \rfloor = 12$.

## The general bound and beyond

Turán's theorem is the first extremal result: it says that forbidding one small subgraph caps the edge count and identifies the extremal graph. The formula $\lfloor (1 - 1/r) n^2 / 2 \rfloor$ grows quadratically in $n$ for fixed $r$. Forbidding a non-bipartite graph gives a similar quadratic cap, while forbidding a bipartite graph allows far more edges, a contrast made precise by the Erdős-Stone theorem.

## Theorem (Turan's theorem)

The maximum number of edges in a graph on $n$ vertices with no $K_{r+1}$ is attained by the complete $r$-partite graph with parts as equal as possible, and equals $\left(1-\frac1r\right)\frac{n^2}{2}$ rounded down.

## Proof

Induction on $n$: a $K_{r+1}$-free graph has a vertex of degree at most $(1-1/r)n$, otherwise the neighbourhood would contain a $K_r$ by induction and with the vertex form a $K_{r+1}$. Deleting such a vertex and inducding gives the bound, and the complete balanced $r$-partite graph has exactly that many edges and no $K_{r+1}$ because $r+1$ vertices would force two into one part.

## Worked example

**Step 1.** $n=6$, $r=2$: triangle-free graphs have at most $36/4=9$ edges.
**Step 2.** The balanced bipartition $3+3$ with all cross edges has $3\cdot3=9$ edges.
**Step 3.** Mantel's bound $n^2/4=9$ is attained.

**Answer.** 9 edges, the complete bipartite graph $K_{3,3}$.

**Check.** Any triangle in $K_{3,3}$ would need three vertices pairwise adjacent, but two would lie in the same part and not be joined.

### Common mistake

taking the union of cliques instead of complete multipartite graphs; cliques of size $r$ on $n$ vertices give fewer edges than the balanced partition.
