# Decomposition

Decomposition splits a large problem into subproblems that are coupled by a few constraints. Prices on those constraints coordinate the subproblems.

## Blocks

The variables divide into groups that appear in separate constraints. Only a few rows link the groups, and those rows are the coupling.

## Coordinating

The master problem chooses the prices and each subproblem solves its own block. The prices are updated until the subproblem decisions agree with the coupling rows.

## Dual prices

A price is the shadow price of a coupling row. A positive price tells the subproblems to use less of the shared resource.

To check your understanding, identify independent blocks, set prices and read a shadow price.

Decomposition replaces one large solve with many small ones and a price loop.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Solve \(\min x_1^2+2x_2^2\) subject to \(x_1+x_2=10\) by decomposition.

**Step 1. Attach a price.** With multiplier \(\lambda\), block 1 minimises \(x_1^2+\lambda x_1\), giving \(x_1=-\lambda/2\). Block 2 minimises \(2x_2^2+\lambda x_2\), giving \(x_2=-\lambda/4\).

**Step 2. Enforce the coupling.** \(-\lambda/2-\lambda/4=10\), so \(\lambda=-40/3\).

**Step 3. Recover the blocks.** \(x_1=20/3\approx6.67\) and \(x_2=10/3\approx3.33\).

**Answer.** The decomposed solution matches the joint solve, with each block solved without seeing the other's variables.

**Check.** Substituting into the constraint gives \(10\), and the objective is \(44.4+22.2=66.7\), the joint minimum.

## Theorem

Dual decomposition splits a problem whose only coupling is through shared constraints into independent block subproblems driven by a common price. The price update needs only the summed block responses, so the coordination cost does not grow with the block sizes.

### Common mistake

Expecting exact feasibility at every iteration. The blocks minimise their own Lagrangians, and feasibility is reached only at convergence of the price.
