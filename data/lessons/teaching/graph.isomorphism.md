# Graph Isomorphism

**Isomorphism:** Two graphs $G$ and $H$ are isomorphic when a bijection $\varphi: V(G) \to V(H)$ preserves adjacency and non-adjacency: $uv$ is an edge of $G$ exactly when $\varphi(u)\varphi(v)$ is an edge of $H$. The map is an isomorphism, and isomorphism is an equivalence relation on graphs.

## Same structure, different labels

An isomorphism is a relabelling. The drawing, the vertex names and the order of the edge list are irrelevant; only the incidence pattern matters. Every graph is isomorphic to itself, the inverse of an isomorphism is an isomorphism, and a composition of isomorphisms is an isomorphism, which is why "isomorphic" is an equivalence relation.

## Worked: degree sequences

1. The path $P_4$ has degree sequence $(1,1,2,2)$.
2. The cycle $C_4$ has degree sequence $(2,2,2,2)$.
3. The sequences differ, so the graphs are not isomorphic.

The degree sequence is necessary but not sufficient: two graphs can share it and still differ in structure. The complement, the number of triangles and the spectrum are further invariants that can separate them.

## Invariants and non-invariants

A quantity preserved by every isomorphism is an invariant. Vertex count, edge count, degree multiset, number of connected components and diameter are invariants. The drawing, the labels and the edge ordering are not. To prove two graphs isomorphic, exhibit the bijection; to prove them non-isomorphic, find one invariant they disagree on.

## Theorem (isomorphism invariants do not characterise graphs)

An isomorphism is a bijection of vertex sets preserving adjacency. Isomorphic graphs share the degree sequence, the number of cycles of each length, the number of components, and the adjacency spectrum; equal degree sequences do not imply isomorphism.

## Proof

A bijection preserving adjacency maps edges to edges and non-edges to non-edges, so it carries every structural count to the same count; the adjacency matrices are then related by a simultaneous permutation of rows and columns, which preserves the characteristic polynomial and hence the spectrum. The converse fails by the example below.

## Worked example

**Step 1.** Take $G=C_6$ and $H=K_3\cup K_3$.

**Step 2.** Both are 2-regular on six vertices, so both have degree sequence $(2,2,2,2,2,2)$ and six edges.

**Step 3.** $G$ is connected, $H$ has two components, so no bijection can preserve adjacency.

**Answer.** $C_6\not\cong K_3\cup K_3$ despite identical degree sequences.

**Check.** The spectrum of $C_6$ is $\{2,1,1,-1,-1,-2\}$ while that of $2K_3$ is $\{2,2,-1,-1,-1,-1\}$, a second invariant separating them.

### Common mistake

deciding isomorphism from the degree sequence alone, which this pair refutes.
