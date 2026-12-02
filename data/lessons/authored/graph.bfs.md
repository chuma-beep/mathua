# Breadth-first search

Breadth-first search visits vertices in layers by distance. It finds shortest paths in an unweighted graph.

## Layers

The source is at distance 0. Its neighbours are at distance 1. Every vertex is reached by a shortest path, so its distance is the number of layers between it and the source.

## The queue order

A queue processes vertices in the order they were discovered. All vertices at one distance are processed before any vertex at the next distance. The visit order is therefore nondecreasing in distance.

## Counting a layer

The number of vertices at a given distance can be counted from the distance array. It is not the same as the number of vertices within that distance. The layer is exactly the set of vertices whose distance equals the target distance.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (breadth-first search computes distances)

Breadth-first search from $s$ visits vertices in nondecreasing distance from $s$ and assigns each vertex its exact distance, producing a shortest-path tree in $O(n+m)$ time.

## Proof

The queue invariant is that distances are assigned in nondecreasing order: when a vertex at distance $d$ is dequeued, all its undiscovered neighbours are at distance $d+1$, so they are labelled $d+1$ and appended. Since every edge joins vertices whose distances differ by at most one, no shorter route can exist, so the labels are the true distances.

## Worked example

**Step 1.** From $s$ in the path $s-a-b-c$ with a cross edge $a-c$.
**Step 2.** BFS labels $a=1$, $c$ is reached from $a$ at 2, and $b=2$ from $a$.
**Step 3.** The edge $a-c$ would suggest $c=2$, which is already the label, so no update occurs.

**Answer.** Distances $0,1,2,3$ along the path and $c=2$, the true minimum.

**Check.** The edge $b-c$ joins distance 2 to distance 2, confirming distances differ by at most one across every edge.

### Common mistake

relabelling a vertex when a second path reaches it; BFS sets each label once and a later edge cannot improve it.
