# The alternating direction step

The alternating direction method splits a variable into two copies and updates one at a time. Each update is a simpler problem than the joint one.

## The split variable

The original variable is replaced by two copies tied by an equality. The objective keeps one copy and the constraint keeps the other.

## The two updates

The first copy minimises the objective plus the penalty, and the second enforces the constraint plus the penalty. Alternating them costs one solve each.

## Stopping

The primal residual measures the disagreement between the copies and the dual residual measures the change in the multiplier. Both must be small.

To check your understanding, fix the second copy, fix the first copy and subtract the copies.

Each subproblem is often closed form. That is why the method scales even when the joint problem does not.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(\tfrac12(x - 3)^2 + |z|\) subject to \(x = z\).

**Step 1.** With \(x = z = t\) the problem is \(\tfrac12(t-3)^2 + |t|\). For \(t \ge 0\) the derivative is \(t - 3 + 1\), so \(t = 2\); for \(t < 0\) it is \(t - 3 - 1 < 0\), so no negative minimiser. The optimum is \(t = 2\) with value \(\tfrac12 + 2 = 2.5\).

**Step 2.** Write the ADMM form with multiplier \(u\) and penalty \(\rho = 1\). The \(x\)-update minimises \(\tfrac12(x-3)^2 + \tfrac12(x - z + u)^2\), so \(x = (3 + z - u)/2\).

**Step 3.** The \(z\)-update minimises \(|z| + \tfrac12(z - x - u)^2\), which is the soft-threshold \(z = S_{1}(x + u)\), where \(S_\kappa(w) = \operatorname{sign}(w)\max(|w| - \kappa, 0)\).

**Step 4.** Start from \(z = 0\), \(u = 0\): \(x = 1.5\), \(z = S_1(1.5) = 0.5\), \(u = 1.0\).

**Step 5.** Next: \(x = (3 + 0.5 - 1)/2 = 1.25\), \(z = S_1(2.25) = 1.25\), \(u = 1.0\).

**Answer.** The iterates approach \(x = z = 2\), matching the direct solution.

**Check.** At the fixed point \(x = z = 2\), \(u = 1\), and the \(z\)-update returns \(S_1(3) = 2\), consistent.

## Derivation

ADMM splits \(\min f(x) + g(z)\) subject to \(Ax + Bz = c\) into three steps: minimise the augmented Lagrangian over \(x\), then over \(z\), then update the dual. The \(x\)-step uses only \(f\), the \(z\)-step only \(g\), so each can be easy even when the sum is not. Convergence follows from the convexity of \(f\) and \(g\) and the fact that the augmented Lagrangian is strictly convex in the split when \(A\) and \(B\) have full column rank. The penalty \(\rho\) scales both the quadratic term and the dual variable, and the method is invariant to that scaling.

### Common mistake

Treating the \(z\)-update as a plain least-squares step when \(g\) is non-smooth. The proximal term \(\tfrac{\rho}{2}\|z - (x+u)\|^2\) plus \(g\) is a proximal operator, and for the \(1\)-norm it is the soft-threshold, not the average.
