# Dual certificates

A dual certificate is a dual feasible point whose value proves a bound on the primal optimum. When the bound meets a primal value, the certificate proves optimality.

## The bound

Weak duality says every dual feasible value bounds a minimisation from below. A certificate is therefore a checkable proof of a bound rather than a claim about an algorithm.

## The gap

If a primal feasible point and a dual certificate have the same value, both are optimal. The gap is the only quantity that needs to be checked.

## Certificates in practice

Solvers return a certificate with the solution. A certificate that is slightly infeasible is a numerical warning rather than a proof.

To check your understanding, evaluate the dual objective, compute the gap and test a certificate.

A certificate converts an answer into a check: plug in, evaluate and compare.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Certify that \(1\) is optimal for "minimise \(x+y\) subject to \(x+y=1\)" using a dual point.

**Step 1. Pick a multiplier.** Take \(\lambda=1\) for the equality.

**Step 2. Check dual feasibility.** The dual function is \(g(\lambda)=\inf_{x,y}\{x+y+\lambda(1-x-y)\}\), which equals \(1\) when \(\lambda=1\) and \(-\infty\) otherwise.

**Step 3. Compare.** \(g(1)=1\) and the primal feasible point \((0.5,0.5)\) gives \(1\). The two values meet.

**Answer.** \(\lambda=1\) is a dual certificate of optimality for every feasible point.

**Check.** A certificate must be checked against the problem data, not against the primal solution, and here the check uses only the objective and the constraint.

## Theorem

A dual feasible point whose value equals a primal feasible value certifies both as optimal. This is the form used in verification: the certificate can be checked in polynomial time without solving the problem again.

### Common mistake

Calling any feasible dual point a certificate of optimality. A certificate needs the matching primal value, or it only proves a bound.
