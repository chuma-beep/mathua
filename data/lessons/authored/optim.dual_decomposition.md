# Dual decomposition

When the constraints couple blocks only through prices, the dual splits into independent subproblems. Each block then solves its own problem at the current price.

## Split the objective

The objective is a sum of block objectives and the coupling appears only in shared constraints. Relaxing those constraints with multipliers removes the coupling.

## The dual price

Each shared constraint carries one price. Given the prices, every block minimises its own Lagrangian without looking at the other blocks.

## Coordinating subproblems

A master update raises or lowers the prices from the subproblem responses. The blocks never exchange data directly, only prices.

To check your understanding, fix the shared price, multiply each shared constraint by its price and count the blocks.

Dual decomposition needs the coupling to be linear. A nonlinear coupling would leave the subproblems dependent on each other.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(x_1^2 + x_2^2\) subject to \(x_1 + x_2 = 1\).

**Step 1.** Put the constraint into the Lagrangian with multiplier \(y\): \(L(x,y) = x_1^2 + x_2^2 + y(x_1 + x_2 - 1)\).

**Step 2.** Each block minimises independently: \(2x_i + y = 0\), so \(x_i = -y/2\).

**Step 3.** Substitute back: \(g(y) = \tfrac{y^2}{4} + \tfrac{y^2}{4} + y(-y - 1) = -\tfrac{y^2}{2} - y\).

**Step 4.** Maximise the concave dual: \(-y - 1 = 0\), so \(y = -1\) and \(g(-1) = \tfrac12\).

**Step 5.** Return the primal point: \(x_i = -(-1)/2 = \tfrac12\).

**Answer.** \(x = (\tfrac12, \tfrac12)\) with value \(\tfrac12\), certified because the dual value equals it.

**Check.** The constraint holds and \(x_1^2 + x_2^2 = \tfrac14 + \tfrac14 = \tfrac12\). The two blocks were solved without knowing each other's variables, and only the scalar \(y\) coupled them.

## Derivation

Write the problem as \(\min \sum_i f_i(x_i)\) subject to \(\sum_i A_i x_i = b\). The Lagrangian separates:
\[
g(y) = \sum_i \min_{x_i}\big(f_i(x_i) + y^\top A_i x_i\big) - y^\top b .
\]
Each inner minimisation involves one block and no other, so the subproblems run in parallel and report only their \(A_i x_i\). The master maximises the concave \(g\) over \(y\), whose dimension is the number of coupling constraints rather than the number of variables. The master update is \(y \leftarrow y + \alpha(\sum_i A_i x_i - b)\): raise the price when the shared constraint is violated. Strong duality for a convex problem with a Slater point makes the dual value the primal optimum, so the converged \(y\) certifies the answer.

### Common mistake

Passing the whole objective to every subproblem. Each subproblem must see only its own \(f_i\) plus the price term \(y^\top A_i x_i\); giving it the shared constraint as well rebuilds the original problem and removes the decomposition.
