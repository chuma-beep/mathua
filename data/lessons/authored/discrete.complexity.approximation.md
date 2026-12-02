# Approximation algorithms

An approximation algorithm returns a feasible solution whose value is within a proven factor of the optimum. The factor is the price paid for polynomial running time on a hard problem.

## The ratio

For minimisation, a \(\rho\)-approximation satisfies \(\mathrm{cost}\le\rho\cdot\mathrm{OPT}\). For maximisation the inequality reverses.

## Schemes

A PTAS achieves ratio \(1+\epsilon\) in time polynomial in the input for fixed \(\epsilon\). An FPTAS is additionally polynomial in \(1/\epsilon\).

## Hardness of approximation

Some problems admit no constant-factor approximation unless P equals NP. The PCP theorem supplies many such thresholds.

To check your understanding, compare with the optimum, fix epsilon and name the threshold.

Approximation is a contract: a proven ratio in polynomial time. The ratio is a worst-case promise, not an average-case observation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (vertex cover has a 2-approximation)

Let $M$ be a maximal matching in a graph $G$. Then the set of endpoints of $M$ is a vertex cover, and its size is at most twice the minimum vertex cover.

## Proof

The endpoints of a maximal matching cover every edge: if some edge had both endpoints uncovered, it could be added to $M$, contradicting maximality. For the bound, any vertex cover must contain at least one endpoint of each edge of $M$, and the edges of a matching are disjoint, so the minimum cover has size at least $|M|$. The constructed cover has size $2|M|$, hence at most twice the optimum.

## Worked example

Take the path $1-2-3-4-5$ and find a maximal matching and cover.

**Step 1.** Greedily match $(1,2)$ and $(3,4)$; the edge $(4,5)$ cannot extend the matching because 4 is used, so $M=\{(1,2),(3,4)\}$ is maximal.

**Step 2.** The endpoints give the cover $\{1,2,3,4\}$ of size 4.

**Step 3.** The minimum cover is $\{2,4\}$ of size 2.

**Answer.** The approximation returns 4, the optimum is 2, and the ratio is exactly 2.

**Check.** Every edge is covered by $\{1,2,3,4\}$; the ratio $4/2=2$ meets the guarantee, and no larger ratio is possible for this algorithm.

### Common mistake

Assuming every NP-hard problem admits a constant-factor approximation. Maximum clique has no constant-factor approximation unless P = NP, and set cover has only a logarithmic one; the guarantee must be proved per problem.
