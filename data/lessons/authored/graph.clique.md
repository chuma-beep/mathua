# Clique number

A clique is a set of vertices that are all pairwise adjacent. The clique number is the size of the largest clique.

## Cliques

A clique of size 1 is a single vertex. A clique of size 2 is an edge. A clique of size k requires every pair among its k vertices to be joined by an edge.

## The clique number

The clique number is the maximum size of a clique. It is found by checking all vertex subsets in a small graph. The empty set is not counted.

## Maximum cliques

A maximum clique is a clique whose size equals the clique number. There can be several maximum cliques. Counting them requires checking every subset of that size.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (cliques and the clique number)

A clique is a set of pairwise adjacent vertices; the clique number $\omega(G)$ is its maximum size, equal to the independence number of the complement, and $\chi(G)\ge\omega(G)$ with equality for perfect graphs.

## Proof

Every vertex of a clique must receive a distinct colour, since all pairs are adjacent, so any colouring uses at least $\omega$ colours. A set is a clique of $G$ exactly when it is independent in $\bar G$, giving $\omega(G)=\alpha(\bar G)$. For perfect graphs the equality $\chi=\omega$ holds on every induced subgraph by definition.

## Worked example

**Step 1.** $C_5$ has $\omega=2$ since it has edges but no triangle.
**Step 2.** $\chi(C_5)=3$, strictly greater than $\omega$.
**Step 3.** So $C_5$ is not perfect.

**Answer.** $\omega(C_5)=2$ and $\chi(C_5)=3$.

**Check.** The complement of $C_5$ is again $C_5$, whose independence number is 2, matching $\omega=2$.

### Common mistake

reading off cliques from degrees; a high degree does not create a large clique.
