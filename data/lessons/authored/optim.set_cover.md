# Set cover

Set cover chooses the fewest sets whose union contains every element. It is an integer program with a binary variable per set and one covering constraint per element. Vertex cover is the special case where each set has two elements, namely the endpoints of an edge.

## Testing a cover

For each element, check whether at least one chosen set contains it. A single uncovered element disqualifies the selection. The test is a union computation, and it is the feasibility check for both the integer model and any heuristic.

## Finding a minimum cover

For a small instance, enumerate subsets of sets in increasing size and stop at the first cover. That is exact and finite. For larger instances, the LP relaxation gives a lower bound and a greedy choice by coverage gives an upper bound, and the two together bound the optimum.

## Comparing with a vertex cover

A vertex cover is a set cover whose elements are edges and whose sets are the stars at each vertex. The reduction shows why set cover is at least as hard as vertex cover. A cover of a graph by vertices is therefore a special case, and a general set cover instance need not come from a graph.

Set cover is the general covering model behind many selection problems. Its LP relaxation and its greedy bound are the two facts most often used in practice.

## Worked example

Cover \(\{1,2,3,4\}\) with \(A=\{1,2\}\), \(B=\{2,3\}\), \(C=\{3,4\}\), \(D=\{1,4\}\), each at cost \(1\).

**Step 1. Try one set.** No single set covers all four elements.

**Step 2. Try pairs.** \(A\cup C=\{1,2,3,4\}\) works, and so does \(B\cup D\).

**Answer.** The minimum is \(2\), either \(\{A,C\}\) or \(\{B,D\}\).

**Check.** Every element appears in at least one chosen set: \(1\in A\), \(2\in A\), \(3\in C\), \(4\in C\).

## Derivation

The integer program is \(\min\sum c_Sx_S\) subject to \(\sum_{S\ni e}x_S\ge1\) for each element and \(x_S\in\{0,1\}\). Dropping integrality gives a linear relaxation whose value can be half of the integer optimum, as the four-set instance shows: setting every \(x_S=0.5\) covers each element twice at cost \(2\), which here happens to coincide.

### Common mistake

Assuming the greedy choice by coverage is optimal. The set that covers most elements can crowd out two cheaper sets that cover the rest.
