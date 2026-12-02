# Graph Automorphisms

## Symmetries of a Graph

An automorphism is a bijection from a graph to itself that preserves adjacency. Automorphisms are exactly the isomorphisms whose domain and codomain are the same graph. They describe the symmetries that survive when the labels are ignored.

The identity map is always an automorphism, and the set of all automorphisms forms a group under composition. That group records how many distinct labelings of the graph represent the same unlabeled structure.

## Counting Automorphisms

The complete graph K_n has n! automorphisms because every permutation of its vertices preserves adjacency. The cycle graph C_n has 2n automorphisms, coming from n rotations and n reflections. The path graph P_n has only two automorphisms, the identity and the reversal.

For a complete bipartite graph with parts of different sizes, the count is m! times n!, because each part must map onto itself. When the parts have equal size, the two parts can also be swapped, doubling the count.

## Automorphism Groups

Automorphism groups connect graph theory with group theory: every finite group occurs as the automorphism group of some graph, although the construction may need many vertices. This makes graph symmetry a rich source of examples.

Counting automorphisms is often done by fixing a small set of vertices that determines the rest of the map. The orbit-stabilizer relation then turns the count into a product of choices, which is why highly symmetric graphs have large automorphism groups.

## Theorem (automorphism groups of cycles and complete graphs)

The automorphisms of $G$ form a subgroup $\operatorname{Aut}(G)\le S_n$. For the cycle, $|\operatorname{Aut}(C_n)|=2n$; for the complete graph, $|\operatorname{Aut}(K_n)|=n!$; for the path, $|\operatorname{Aut}(P_n)|=2$ when $n\ge2$.

## Proof

Composition of automorphisms is an automorphism and the inverse of a bijective adjacency-preserving map also preserves adjacency, so the set is a group. A cycle is determined up to isomorphism by the image of one vertex and the choice of direction, giving $n\cdot2=2n$ maps. A complete graph has every pair adjacent, so every permutation is an automorphism. A path has its two end vertices as the only degree-1 vertices, so an automorphism either fixes or swaps the ends, and that choice determines the rest, giving two.

## Worked example

**Step 1.** $C_4$ has four rotations and four reflections, so $|\operatorname{Aut}(C_4)|=8$.

**Step 2.** The reflection fixing vertices 1 and 3 swaps 2 and 4, and it preserves adjacency.

**Step 3.** $|\operatorname{Aut}(K_4)|=24$ and $|\operatorname{Aut}(P_4)|=2$.

**Answer.** $8$, $24$ and $2$ respectively.

**Check.** The identity and the reversal are the only path automorphisms; a reflection of the path would move the endpoints, which have degree 1 and must map to degree-1 vertices.

### Common mistake

counting only rotations for a cycle and forgetting the $n$ reflections.
