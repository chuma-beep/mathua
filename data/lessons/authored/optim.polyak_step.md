# The Polyak step size

The Polyak step uses an estimate of the optimal value to set the step. It removes the tuning that a plain diminishing schedule needs.

## The unknown optimum

The step formula divides the gap to the estimated optimum by the squared norm of the subgradient. The estimate can be the best value seen so far.

## The step formula

A larger gap gives a longer step and a larger subgradient gives a shorter one. The step is exactly the distance that would reach the target along the chosen direction.

## The stopping test

When the best value is within the tolerance of the estimate the method stops. The gap also supplies a certificate of near optimality.

To check your understanding, compute the value gap, compare the new value with the best and subtract the best value from the estimate.

The estimate must not be below the true optimum. A lower estimate makes the step too long and can destabilise the method.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(x) = |x|\) with known optimal value \(f^\star = 0\), from \(x_0 = 3\).

**Step 1.** At \(x_0 = 3\) a subgradient is \(g_0 = 1\) and \(f(x_0) - f^\star = 3\).

**Step 2.** The Polyak step is \(t_0 = \dfrac{f(x_0) - f^\star}{\|g_0\|^2} = 3\).

**Step 3.** The update is \(x_1 = 3 - 3 \cdot 1 = 0\), which is the minimiser.

**Step 4.** At \(x_1 = 0\) the subgradient can be \(0\), giving \(t_1 = 0\) and no further movement.

**Answer.** One step reaches \(x = 0\) exactly.

**Check.** For a general \(f\), the step satisfies \(f(x_k) - t_k\|g_k\|^2 = f^\star\), so the squared-distance expansion shows \(\|x_{k+1} - x^\star\| \le \|x_k - x^\star\|\): the distance to the optimum never increases.

## Derivation

With \(t_k = (f(x_k) - f^\star)/\|g_k\|^2\) the distance recursion becomes
\[
\|x_{k+1} - x^\star\|^2 \le \|x_k - x^\star\|^2 - \frac{(f(x_k)-f^\star)^2}{\|g_k\|^2},
\]
so each step removes an amount controlled by the optimality gap, and summing gives
\[
\min_{i\le k} f(x_i) - f^\star \le \frac{\|x_0 - x^\star\|\,G}{\sqrt{k}}
\]
for \(\|g_i\| \le G\). The step is the largest one that cannot overshoot: a longer step would pass the optimum by more than the current gap allows. The practical difficulty is that \(f^\star\) is usually unknown; replacing it by a decreasing estimate is the basis of several adaptive variants.

### Common mistake

Using the Polyak step with a guessed \(f^\star\) far below the true optimum. The step is then too large, the distance recursion stops contracting, and the iterates can cycle or diverge.
