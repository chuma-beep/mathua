# The friendship theorem

The friendship theorem says that a graph in which every two vertices have exactly one common neighbour is a windmill of triangles sharing one vertex.

## The windmill

The windmill \(F_k\) consists of \(k\) triangles sharing a single common vertex. It has \(2k+1\) vertices, \(3k\) edges and \(k\) triangles.

## The conclusion

If every pair of distinct vertices has exactly one common neighbour, the graph is \(F_k\) for some \(k\). The shared vertex is adjacent to every other vertex, and the remaining edges form a perfect matching.

## Counting the pairs

Each triangle of the windmill supplies the unique common neighbour for its two outer vertices. The common vertex pairs with every other vertex through the triangle that contains it, which is why no other graph survives the condition.

To check your understanding, count the vertices, name the shared vertex and assign a triangle to a pair.

A single common neighbour for every pair forces a very rigid structure, and the windmill is the only one.

## Theorem (the friendship theorem)

If every two distinct vertices of a finite graph have exactly one common neighbour, then the graph is a windmill of triangles sharing a single vertex: it has an odd number $n=2k+1$ of vertices and $3k$ edges.

## Proof

Let $A$ be the adjacency matrix. The hypothesis says $A^2=J+D-I$ where $D$ is diagonal with the degrees, since the off-diagonal entries of $A^2$ are all 1. Comparing the diagonal entries and counting paths of length two from a vertex to its neighbours forces all degrees to be equal: if $u,v$ are non-adjacent then counting common neighbours of $u$ with each neighbour of $v$ gives $d_u=d_v$, and adjacency propagates the same value. With common degree $k$, $A^2=J+(k-1)I$; the eigenvalues are $k$ once (on the all-ones vector) and the roots of $x^2=k-1$ with multiplicity $(n-1)/2$. Integrality of the trace forces the square root to be rational, so it is an integer $s$ with $k-1=s^2$, and the multiplicity of each root is $s^2$; then $n=2s^2+1$ and $k=s^2+1$. The remaining step, from Wilf, shows that a vertex adjacent to all others must exist, and its neighbours pair off into $s^2$ triangles, giving the windmill.

## Worked example

**Step 1.** A single triangle has $n=3$, and each pair of vertices shares the third.
**Step 2.** A windmill of two triangles sharing a hub: a hub and a leaf share the leaf$\'$s triangle partner, and two leaves in the same triangle share the hub.
**Step 3.** Two leaves from different triangles share only the hub.

**Answer.** Every pair has exactly one common neighbour, so the windmill satisfies the hypothesis for each $k$.

**Check.** Count: $k$ triangles give $2k+1$ vertices and $3k$ edges, and $3k=3(n-1)/2$.

### Common mistake

concluding that the graph must be a single triangle; the windmill of any number of triangles also satisfies the hypothesis.
