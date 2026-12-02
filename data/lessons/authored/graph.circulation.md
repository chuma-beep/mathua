# Circulations

A circulation is a flow with no source and no sink. Every vertex conserves flow, and the feasible circulations form a cone.

## Conservation

At every vertex the inflow equals the outflow. A circulation can carry flow around a cycle without any external supply, and the zero flow is always feasible.

## Lower bounds

With lower bounds \(l_e\) and upper bounds \(u_e\), a feasible circulation exists exactly when every cut has enough capacity to absorb the lower bounds crossing it. Subtracting the lower bounds turns the question into an ordinary flow feasibility problem.

## Cycle decomposition

Every circulation decomposes into flows around simple cycles. The decomposition is not unique, but the total flow on any cut is fixed by the circulation.

To check your understanding, balance inflow and outflow, subtract the lower bounds and find a positive cycle.

Remove the source and sink, and what remains is a flow that only moves in loops.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (feasible circulations)

Given lower and upper bounds $l(e)\le f(e)\le u(e)$, a feasible circulation exists if and only if the maximum flow in the auxiliary network built from the lower bounds saturates every demand edge, and the set of feasible circulations is a polytope whose vertices are integral when the bounds are integral.

## Proof

Subtract the lower bounds to get a flow problem with capacities $u-l$ and demands $b(v)=\sum_{\text{in}}l-\sum_{\text{out}}l$. Add a super-source and super-sink and ask for a flow saturating all edges out of the super-source; a saturating flow exists exactly when conservation can be restored, which is exactly feasibility. Integrality follows from the integrality of max-flow.

## Worked example

**Step 1.** Triangle with $l=1$, $u=2$ on every edge.
**Step 2.** The demands from the lower bounds cancel around the cycle, so the auxiliary flow is zero and the lower bounds themselves form a circulation.
**Step 3.** The flow $f\equiv1$ is feasible and the flow $f\equiv2$ is feasible too.

**Answer.** Every constant value between 1 and 2 on the triangle is a feasible circulation.

**Check.** Conservation at each vertex: one unit in and one unit out along the two incident edges, for both extreme flows.

### Common mistake

checking only the upper bounds; the lower bounds create demands that must be balanced somewhere else.
