# Consensus ADMM

Consensus ADMM gives each block a local copy of the shared variable. The copies are pulled together by a penalty, and the average is the consensus value.

## Local copies

Every block keeps its own copy of the global variable. Its local objective sees only its copy, so the blocks stay independent.

## The consensus penalty

A quadratic penalty measures each copy against the global average. The penalty weight controls how strictly the copies must agree.

## The update order

Each block updates its copy, then the global variable becomes the average, then the dual variables absorb the disagreement. One pass is one ADMM iteration.

To check your understanding, sum the local copies, subtract the average from a copy and compute each deviation.

The average is what makes the method distributed. No block ever sees another block's data, only the shared average.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \((x_1 - 1)^2 + (x_2 - 3)^2\), with no coupling constraint, by forcing both variables to a shared value \(z\).

**Step 1.** The consensus solution is \(z = (1 + 3)/2 = 2\), because the sum of squared deviations is minimised at the mean.

**Step 2.** Run one ADMM iteration with penalty \(\rho = 1\), starting from \(z = 0\), duals \(u_1 = u_2 = 0\). The \(x\)-update minimises \((x_i - a_i)^2 + (x_i - z + u_i)^2\), giving \(x_i = (a_i + z - u_i)/2\). So \(x_1 = 0.5\) and \(x_2 = 1.5\).

**Step 3.** The \(z\)-update minimises \(\sum_i (x_i - z + u_i)^2\), giving \(z = \operatorname{mean}(x_i + u_i) = 1\).

**Step 4.** The dual update is \(u_i \leftarrow u_i + x_i - z\), giving \(u_1 = -0.5\) and \(u_2 = 0.5\).

**Step 5.** Second iteration: \(x_1 = (1 + 1 + 0.5)/2 = 1.25\), \(x_2 = (3 + 1 - 0.5)/2 = 1.75\), \(z = 1.5\), \(u_1 = -0.75\), \(u_2 = 0.75\).

**Answer.** The shared value moves \(0 \to 1 \to 1.5\) toward \(2\), with the duals growing to pull it there.

**Check.** At the fixed point \(x_i = z = 2\) and the duals stop changing, since \(x_i - z = 0\).

## Derivation

Consensus ADMM writes the problem as \(\min \sum_i f_i(x_i)\) subject to \(x_i = z\). The augmented Lagrangian is
\[
\sum_i \left(f_i(x_i) + u_i^\top(x_i - z) + \tfrac{\rho}{2}\|x_i - z\|^2\right).
\]
Minimising over each \(x_i\) is independent, minimising over \(z\) gives the average of \(x_i + u_i/\rho\), and the dual ascent step closes the loop. The method converges for any \(\rho > 0\) on a convex problem with a solution, and the averaging step is what enforces consensus without a central linear solve.

### Common mistake

Choosing an enormous \(\rho\) to force consensus quickly. Large \(\rho\) makes the \(x\)-updates nearly equal to \(z\), so progress toward the true minimiser slows dramatically; \(\rho\) balances primal feasibility against objective progress.
