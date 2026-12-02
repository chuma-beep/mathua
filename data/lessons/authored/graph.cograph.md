# Cographs

Cographs are built from single vertices by disjoint union and join. They are exactly the graphs with no induced path on four vertices.

## Cotrees

A cotree records how a cograph is built. Leaves are vertices, and internal nodes are labelled union or join. A binary cotree with n leaves has n minus one internal nodes.

## Complement and joins

The complement of a cograph is obtained by swapping union and join labels in its cotree. A join adds every edge between its two parts, while a union adds none. Counting edges therefore separates into the edges inside the parts and the edges added by joins.

## P4-free graphs

A P4 is an induced path on four vertices. Cographs are exactly the graphs that contain no induced P4. Checking every four-vertex subset decides P4-freeness on a small graph.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (cographs and cotrees)

Cographs are the graphs with no induced $P_4$; they are exactly the graphs built from a single vertex by disjoint union and complementation, and each has a unique cotree whose internal nodes alternate between union and join.

## Proof

If $G$ has no induced $P_4$, then either $G$ or its complement is disconnected: otherwise take a shortest path between two components of $G$ and a shortest path in the complement, whose union produces an induced $P_4$. Induction on that decomposition builds the cotree, and the operations never create an induced $P_4$, so the classes coincide. Uniqueness follows because the root operation is determined by whether the graph or its complement is disconnected.

## Worked example

**Step 1.** $2K_2$ is a disjoint union of two edges, a cograph.
**Step 2.** Its cotree has a union root with two join nodes, each over two leaves.
**Step 3.** The complement is $C_4$, also a cograph, whose cotree is the complement tree.

**Answer.** $2K_2$ and $C_4$ are cographs with alternating cotrees.

**Check.** $C_4$ has no induced $P_4$: every path of three edges uses all four vertices and has a chord.

### Common mistake

calling $P_4$ a cograph; it is the minimal forbidden induced subgraph.
