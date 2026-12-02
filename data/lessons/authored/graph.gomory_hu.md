# Gomory-Hu trees

A Gomory-Hu tree compresses all pairwise minimum cuts of an undirected graph into a single weighted tree.

## The tree

A Gomory-Hu tree has the same vertices as the graph and \(n-1\) weighted edges. The minimum cut between any two vertices equals the minimum edge weight on the tree path joining them.

## Construction cost

Building the tree needs \(n-1\) maximum-flow computations, one per added tree edge. Each computation splits a current component, so the total is polynomial and independent of the number of vertex pairs.

## Cuts on the tree

Removing a tree edge splits the vertices into the two sides of the corresponding minimum cut. The \(n-1\) tree edges therefore encode \(n-1\) distinct cuts that answer all \(\binom{n}{2}\) pairwise queries.

To check your understanding, count the tree edges, count the flow computations and remove one tree edge.

One weighted tree answers every pairwise minimum-cut question in the original graph.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Gomory-Hu tree)

Every undirected capacitated graph has a tree on the same vertices such that the minimum $s$-$t$ cut value in the graph equals the minimum edge weight on the tree path from $s$ to $t$; the tree is built with $n-1$ max-flow computations.

## Proof

Start with all vertices in one set and repeatedly split a set by a minimum cut between two of its members, recording the cut value on the tree edge; the submodularity of cut functions guarantees that the cut produced separates the two vertices with exactly the required value and that later splits inside each side do not disturb earlier values. After $n-1$ splits the tree has all vertices and the path-minimum property holds by induction.

## Worked example

**Step 1.** The triangle with unit capacities has min cut 2 between any pair.
**Step 2.** A star tree with edge weight 2 on each ray represents it.
**Step 3.** The path between any two leaves has minimum edge weight 2, matching the pair's min cut.

**Answer.** Star with all weights 2, representing all three pairwise min cuts.

**Check.** For the pair joined through the centre, the path has two edges both of weight 2, so the minimum is 2, equal to the cut separating one vertex from the other two.

### Common mistake

reading the tree edge weight as the cut value of that edge in the graph; it is the value of a cut separating the two sides of the split, not an edge capacity.
