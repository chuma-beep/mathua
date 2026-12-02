# Cages

A cage is the smallest regular graph of a given degree and girth. Cages are the extremal witnesses for the Moore bound.

## The Moore bound

A graph of minimum degree \(r\) and girth \(g\) has at least \(1+r+r(r-1)+\cdots+r(r-1)^{(g-3)/2}\) vertices when \(g\) is odd, and one fewer term when \(g\) is even. The bound counts the breadth-first tree around a vertex.

## Known cages

The Petersen graph is the \((3,5)\)-cage with ten vertices, the Heawood graph is the \((3,6)\)-cage with fourteen, and the McGee graph is the \((3,7)\)-cage with twenty-four. The \((4,5)\)-cage is the Robertson graph with nineteen vertices.

## Counting edges

A cage is \(r\)-regular, so it has \(vr/2\) edges for \(v\) vertices. The edge count is always an integer, which rules out a claimed cage of odd order and odd degree.

To check your understanding, sum the levels of the tree, name the Petersen cage and multiply order by degree.

The Moore bound is a counting argument, and a cage is the graph that meets or nearly meets it.

## Theorem (cages and Moore bounds)

A $(d,g)$-cage is a smallest $d$-regular graph of girth $g$. For odd $g=2r+1$ it has at least $1+d\sum_{i=0}^{r-1}(d-1)^i$ vertices, and the Petersen graph is the $(3,5)$-cage with 10 vertices.

## Proof

Take a vertex $v$ and grow the ball of radius $r$ around it. Because the girth is $2r+1$, no vertex repeats within distance $r$ of $v$ along two different paths, so the ball is a tree: the root contributes 1, its $d$ neighbours lie at distance 1, and each subsequent layer multiplies by $d-1$. Hence the Moore bound. The Petersen graph is 3-regular with girth 5 and meets the bound $1+3+3\cdot2=10$.

## Worked example

**Step 1.** $d=3$, $g=5$ gives $r=2$ and the bound $1+3+6=10$.
**Step 2.** The Petersen graph has 10 vertices, is 3-regular and has girth 5.
**Step 3.** So it is a cage.

**Answer.** The Petersen graph is the unique $(3,5)$-cage with 10 vertices.

**Check.** The Petersen graph has 15 edges, and $3\cdot10/2=15$ confirms 3-regularity; its shortest cycle has length 5.

### Common mistake

using the even-girth bound for odd girth, which overcounts the last layer.
