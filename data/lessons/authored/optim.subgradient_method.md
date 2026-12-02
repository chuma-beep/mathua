# The subgradient method

A subgradient method replaces the gradient with any subgradient. The step must shrink over time because a subgradient is not a descent direction.

## The step rule

The update moves against a chosen subgradient scaled by the step. Unlike gradient descent, the new point can have a larger objective value.

## Diminishing steps

A summable step sequence with a divergent sum of squares guarantees convergence. A constant step converges only to a neighbourhood of the optimum.

## The convergence rate

The best objective after k steps is within a constant over the square root of k. The rate is slower than smooth gradient descent, which is the cost of the weaker assumption.

To check your understanding, choose the step rule, pick a subgradient and take the square root of the iteration count.

The method is robust and cheap, one subgradient per iteration. It is the fallback when no smooth structure is available.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(x) = |x|\) by the subgradient method from \(x_0 = 2\) with step \(t_k = 1/k\).

**Step 1.** At \(x_0 = 2\) a subgradient is \(g_0 = 1\), so \(x_1 = 2 - 1 = 1\).

**Step 2.** At \(x_1 = 1\) the subgradient is \(1\), so \(x_2 = 1 - 1/2 = 0.5\).

**Step 3.** At \(x_2 = 0.5\), \(x_3 = 0.5 - 1/3 = 0.1667\), then \(x_4 = 0.1667 - 0.25 = -0.0833\).

**Step 4.** The iterates cross zero and oscillate with shrinking amplitude, since the step no longer fits inside the distance to the optimum.

**Answer.** \(x_k \to 0\), the minimiser, but the function values converge like \(O(1/\sqrt{k})\), not linearly.

**Check.** After four steps \(|x_4| = 0.083\), against the bound \(M/\sqrt{k}\) with \(M = |x_0 - x^\star| = 2\), which gives \(1\) at \(k = 4\): the bound is loose but correct.

## Derivation

The method takes \(x_{k+1} = x_k - t_k g_k\) with \(g_k \in \partial f(x_k)\). Expanding the squared distance to a minimiser \(x^\star\),
\[
\|x_{k+1} - x^\star\|^2 = \|x_k - x^\star\|^2 - 2t_k g_k^\top(x_k - x^\star) + t_k^2\|g_k\|^2 ,
\]
and convexity gives \(g_k^\top(x_k - x^\star) \ge f(x_k) - f(x^\star)\). Rearranging and averaging over \(k\) steps yields
\[
\min_{i \le k} f(x_i) - f^\star \le \frac{\|x_0 - x^\star\|^2 + \sum_i t_i^2 \|g_i\|^2}{2\sum_i t_i},
\]
which with \(t_i = 1/\sqrt{k}\) and bounded subgradients gives \(O(1/\sqrt{k})\). The method is not a descent method: \(f(x_{k+1})\) can exceed \(f(x_k)\), so the reported value must be the best seen, not the last.

### Common mistake

Reporting the final iterate's value. Because the method is not monotone, the best objective seen so far is the only valid answer; tracking it costs one comparison per step.
