# The quadratic assignment problem

The quadratic assignment problem places facilities at locations so that the flow between facilities times the distance between locations is minimised. The objective couples every pair of assignments.

## The model

A permutation matrix assigns facilities to locations. The objective is a double sum over facility pairs and location pairs, and it is quadratic in the permutation entries.

## Linearisation

Introducing a variable for each facility pair and location pair turns the objective linear. The linearisation is exact but the model grows with the fourth power of the instance size.

## Why it is hard

The problem contains the travelling salesman and graph partitioning as special cases. Even small instances resist exact solution, so heuristics and semidefinite relaxations carry the practical load.

To check your understanding, assign by a permutation, create pair variables and contain the salesman.

Quadratic assignment is the archetype of a compact model with a hard structure, and every exact approach pays for the linearisation.

## Worked example

Two facilities and two locations, flow matrix \(F = \begin{pmatrix}0&1\\4&0\end{pmatrix}\) and distance matrix \(D = \begin{pmatrix}0&1\\2&0\end{pmatrix}\). Cost is \(\sum_{i,j} F_{ij} D_{\pi(i)\pi(j)}\).

**Step 1.** Identity assignment: facilities \(1 \to 1\) and \(2 \to 2\). Cost is \(F_{12}D_{12} + F_{21}D_{21} = 1 \cdot 1 + 4 \cdot 2 = 9\).

**Step 2.** Swap assignment: \(1 \to 2\) and \(2 \to 1\). Cost is \(F_{12}D_{21} + F_{21}D_{12} = 1 \cdot 2 + 4 \cdot 1 = 6\).

**Answer.** The swap is optimal, with cost \(6\).

**Check.** Only two permutations exist for two facilities, so comparing them is a complete search.

## Derivation

The quadratic assignment problem is
\[
\min_{\pi}\ \sum_{i,j} F_{ij} D_{\pi(i)\pi(j)},
\]
which is equivalent to \(\min\ \operatorname{tr}(F X D X^\top)\) over permutation matrices \(X\). The objective is quadratic in the permutation and neither convex nor concave, and the problem is NP-hard even for restricted flow structures. The standard relaxation replaces \(X\) by a doubly stochastic matrix, giving a convex problem whose optimum is a lower bound, and rounding the doubly stochastic solution gives a permutation. Tightening with additional valid inequalities improves the bound at the cost of a larger SDP or LP.

### Common mistake

Assuming the identity assignment is optimal when both matrices are diagonal-dominant. The interaction term couples the two permutations, and a swap can reduce the cost even when each matrix looks well behaved on its own, as the example shows.
