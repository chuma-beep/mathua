# Apex graphs

An apex graph becomes planar after deleting one vertex, so a single vertex carries every obstruction to planarity.

## One vertex away from planar

A graph is apex when some vertex \(v\) has \(G-v\) planar. Every planar graph is apex because deleting any vertex keeps it planar, and \(K_5\) is apex because deleting one vertex leaves \(K_4\), which is planar.

## The edge budget

Deleting one vertex removes its incident edges and leaves at most \(3(n-1)-6\) edges by the planar bound. The deleted vertex contributes at most \(n-1\) edges, so an apex graph on \(n\) vertices has at most \(4n-9\) edges.

## Obstructions

The apex property is minor-closed, and the forbidden minors are exactly the graphs that stay nonplanar after any single deletion. A graph with an apex vertex is planar plus one cone, which is why apex graphs sit between planar and toroidal graphs in the minor order.

To check your understanding, delete a vertex and test planarity, apply the planar bound after deletion and close the class under minors.

A single vertex can absorb the whole obstruction, and that is what the apex bound measures.

## Theorem (one apex vertex makes a graph planar)

A graph is $k$-apex when removing at most $k$ vertices leaves a planar graph; the apex number is the least such $k$. Every $n$-vertex graph is $(n-5)$-apex, $K_5$ and $K_{3,3}$ are $1$-apex, and apex graphs are closed under taking minors.

## Proof

Deleting all but five vertices leaves at most $K_5$ on five vertices, which is planar once one more vertex is removed, so $n-5$ vertices suffice. For $K_5$, deleting any vertex leaves $K_4$, which is planar, and $K_5$ itself is not, so the apex number is exactly one. Minors commute with deletion: a minor of $G-v$ is $(G-v)$-minus-edges-and-contractions, which is a minor of $G$ with the image of $v$ deleted.

## Worked example

**Step 1.** $K_6$ has apex number $2$: deleting one vertex leaves $K_5$, still nonplanar.
**Step 2.** Deleting two vertices leaves $K_4$, which is planar.
**Step 3.** The bound $n-5=1$ is not attained here because $K_6$ needs two removals.

**Answer.** $K_6$ is $2$-apex, while $K_5$ and $K_{3,3}$ are $1$-apex.

**Check.** $K_6-v=K_5$ is nonplanar since $K_5$ has $m=10>3\\cdot5-6=9$, and $K_6-\\{u,v\\}=K_4$ is planar.

### Common mistake

Assuming one deletion always suffices, which fails as soon as two disjoint copies of a forbidden minor are present.
