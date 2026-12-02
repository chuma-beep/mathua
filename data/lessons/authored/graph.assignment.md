# The assignment problem

The assignment problem chooses one column for each row of a cost matrix so that the total cost is minimised. For three rows there are only six permutations to check.

## Permutations

An assignment is a permutation of the columns, one column per row. The cost is the sum of the chosen entries. Every permutation is a valid perfect matching.

## The optimum

Compare the six permutation costs and keep the smallest. The minimum is the optimal total cost. If the optimum is unique, the column chosen for each row is also unique.

## Checking a candidate

A proposed assignment is optimal exactly when its cost equals the minimum. Compute its cost and compare. This is a direct check that does not require re-solving the problem.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (the assignment problem)

Assigning $n$ workers to $n$ jobs with costs $c_{ij}$ to minimise total cost is a minimum-cost perfect matching in $K_{n,n}$, solved by the Hungarian algorithm in $O(n^3)$; the dual variables are potentials satisfying $u_i+v_j\le c_{ij}$ with equality on the chosen assignment.

## Proof

The assignment is an integral flow of value $n$ in the bipartite network with unit capacities, so by flow integrality an optimal integral solution exists. Complementary slackness for the transportation linear program says an assignment is optimal exactly when there are potentials with $u_i+v_j=c_{ij}$ on assigned pairs and $u_i+v_j\le c_{ij}$ elsewhere; the Hungarian algorithm maintains feasible potentials and augments until a perfect matching saturates the tight edges.

## Worked example

**Step 1.** Costs $\begin{pmatrix}1&2\\3&1\end{pmatrix}$.
**Step 2.** The two assignments cost $1+1=2$ and $2+3=5$.
**Step 3.** The optimum is 2 with potentials $u=(0,0)$, $v=(1,1)$.

**Answer.** Minimum cost 2.

**Check.** Tightness: $u_1+v_1=1=c_{11}$ and $u_2+v_2=1=c_{22}$, and the off-diagonal constraints $0+1\le2$, $0+1\le3$ hold.

### Common mistake

using a greedy cheapest-edge choice; the row and column conflicts make greedy fail in general.
