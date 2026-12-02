# Fill-reducing orderings

A fill-reducing ordering permutes rows and columns before factorisation so elimination creates fewer new nonzeros. The permutation changes the cost and never the solution.

## Local heuristics

Minimum degree eliminates the vertex of smallest degree first. Reverse Cuthill-McKee instead reduces bandwidth, which helps banded solvers.

## Nested dissection

Recursive separator ordering suits meshes from finite elements. It gives asymptotically optimal fill for two- and three-dimensional grids.

## Trade-offs

Finding the optimal order is NP-hard, so every practical method is a heuristic. The symbolic factorisation measures the result before the numeric phase begins.

To check your understanding, pick the minimum degree, find a separator and recognise the hard problem.

Every sparse direct solver starts by choosing an order.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (fill-reducing orderings trade work for structure)

Minimum-degree ordering eliminates the vertex of smallest current degree at each step, bounding fill heuristically; reverse Cuthill-McKee orders by breadth-first level and then reverses, minimising bandwidth for banded solvers. Neither is optimal, and the choice depends on whether a banded or a general sparse factorisation follows.

## Proof

The graph model makes both statements precise. Fill equals the number of edges added by eliminating vertices, and a vertex of degree $d$ adds at most $d(d-1)/2$ edges, so small degrees are cheap, which is the minimum-degree rule. RCM's breadth-first levels give a numbering in which edges connect nearby levels, so the bandwidth is bounded by the largest level width; reversing the order tends to reduce the profile of the Cholesky factor.

## Worked example

**Step 1.** A $10\times10$ grid under natural ordering has bandwidth 10.
**Step 2.** RCM numbering follows diagonals, giving a bandwidth of 10 as well but a smaller profile, since the nonzero rows are clustered.
**Step 3.** A star graph is the extreme case: natural ordering around the hub gives fill everywhere, while ordering the leaves first gives none.

**Answer.** natural bandwidth 10, RCM the same bandwidth with a smaller profile, and the star graph shows the worst case for a bad ordering.

**Check.** The grid's level width is 10 both ways, which is why the bandwidth is unchanged; the profile improves because the first nonzero in each row moves left.

### Common mistake

using RCM when a general sparse factorisation will follow; the bandwidth is not the quantity that controls fill there.
