# Girth of a Graph

## The Shortest Cycle

The girth of a graph is the length of its shortest cycle. A tree has no cycles, so its girth is infinite by convention. In a graph with cycles, the girth measures how far the graph is from being a tree.

Every cycle contains a shortest cycle, so a finite graph with at least one cycle has a well-defined girth. The value is always at least three, because simple graphs have no cycles of length one or two.

## Girth of Common Families

A cycle graph C_n has girth n, since its only cycle is the whole graph. A complete graph K_n with n at least three has girth three, because any three vertices form a triangle. A complete bipartite graph K_{m,n} with both parts of size at least two has girth four.

These examples show that adding edges generally lowers the girth until triangles or quadrilaterals appear. Graphs with large girth and many edges are important in extremal graph theory and in the design of expanders.

## Bipartite Graphs

A graph is bipartite exactly when it has no odd cycle. Its girth is therefore even whenever the graph contains a cycle. The smallest possible value in a bipartite graph with a cycle is four.

Checking bipartiteness with a two-coloring also detects odd cycles, so it can certify that the girth is not three. For small graphs, a breadth-first search finds the shortest cycle directly.

## Theorem (girth, circumference and the Moore bound)

The girth is the length of a shortest cycle; a graph with minimum degree $\delta\ge2$ and girth $g$ has at least $\delta(\delta-1)^{(g-3)/2}$ vertices when $g$ is odd and at least $2\sum_{i=0}^{g/2-1}(\delta-1)^i$ when $g$ is even, and every graph with minimum degree $\delta$ contains a cycle of length at least $\delta+1$.

## Proof

For the lower bounds grow a ball as in the cage argument, separating the odd and even cases because the last layer closes up differently. For the cycle bound, take a longest path; all neighbours of an endpoint lie on the path, so the path together with the edge to the farthest such neighbour forms a cycle of length at least $\delta+1$.

## Worked example

**Step 1.** $C_6$ has girth 6, minimum degree 2.
**Step 2.** The even bound with $\delta=2$ gives $2(1+1+1)=6$.
**Step 3.** Equality holds, so $C_6$ is a Moore graph for these parameters.

**Answer.** Girth 6 and exactly 6 vertices for $C_6$.

**Check.** A shortest cycle in $C_6$ uses all six vertices; there are no triangles or squares.

### Common mistake

reading the girth from the longest cycle; circumference and girth are opposite extremes.
