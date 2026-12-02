# Graph Homomorphisms

**Homomorphism:** A graph homomorphism $f: G \to H$ maps every vertex of $G$ to a vertex of $H$ so that every edge $uv$ of $G$ maps to an edge $f(u)f(v)$ of $H$. It need not be injective or surjective, and non-adjacent vertices may map to adjacent ones.

## Maps that preserve edges

The condition is one-directional: adjacency in $G$ forces adjacency in $H$, but adjacency in $H$ imposes nothing on the preimages. This is exactly what a coloring does: it collapses each independent color class to a single target vertex while keeping every edge visible in the target.

## Worked: colorings as homomorphisms

1. A proper $k$-coloring of $G$ assigns one of $k$ colors so that adjacent vertices differ.
2. Regard the colors as the vertices of $K_k$.
3. The coloring is a homomorphism $G \to K_k$, because every edge of $G$ joins two different colors, hence an edge of $K_k$.

A graph is $k$-colorable exactly when it has a homomorphism to $K_k$.

## Isomorphism as the bijective case

An isomorphism is a homomorphism that is bijective and whose inverse is also a homomorphism. Requiring only a bijective homomorphism is not enough in general, because it can identify a non-edge with an edge. The homomorphism viewpoint also gives the clique number a dual reading: a clique in $G$ is a homomorphism from $K_r$ into $G$.

## Theorem (graph homomorphisms and colouring)

A homomorphism $G\to H$ maps adjacent vertices to adjacent vertices. A $k$-colouring is exactly a homomorphism $G\to K_k$, so $\chi(G)$ is the least $k$ with such a map, and the existence of $G\to H$ is preserved by composition.

## Proof

Composing homomorphisms is a homomorphism because adjacency is preserved at each stage. A proper colouring assigns to each vertex a colour in $\{1,\dots,k\}$ with adjacent vertices receiving different colours, which is precisely the condition that adjacent vertices map to adjacent vertices of $K_k$, since distinct colours are adjacent in the complete graph.

## Worked example

**Step 1.** $C_5\to K_3$ exists since $\chi(C_5)=3$.
**Step 2.** $C_5\to K_2$ would be a 2-colouring, impossible for an odd cycle.
**Step 3.** $K_3\to C_5$ also exists, mapping the triangle onto a triangle inside the 5-cycle.

**Answer.** $C_5$ and $K_3$ map to each other, showing homomorphism is not antisymmetric.

**Check.** The map sending $1,3,5$ to distinct triangle vertices and $2,4$ to the first two colours keeps every edge mapped to an edge.

### Common mistake

reading $G	o H$ as a subgraph inclusion; a homomorphism may identify vertices and need not be injective.
