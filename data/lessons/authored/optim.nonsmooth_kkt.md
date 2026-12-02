# KKT conditions without smoothness

Without differentiability the KKT gradient condition becomes an inclusion. Zero must lie in the sum of the objective subdifferential and the constraint normals.

## Subdifferentials in KKT

Each nonsmooth term contributes a set rather than a vector. The stationarity condition asks whether the sets can combine to contain zero.

## The inclusion

The sum of the subdifferentials plus the multiplier-weighted constraint normals must contain zero. A single choice from each set is enough to witness it.

## Verifying a point

A candidate is checked by finding one subgradient from each set that satisfies the inclusion. Failure means no such choice exists, so the point is not optimal.

To check your understanding, list the subgradients of each term, choose one element from each set and check each active constraint.

The inclusion is harder to check than an equation because it is existential. Small instances are checked by enumerating the active pieces.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(x) = |x|\) subject to \(x \ge 1\).

**Step 1.** The feasible set is \(C = [1, \infty)\), and the normal cone at \(x = 1\) is \(N_C(1) = (-\infty, 0]\).

**Step 2.** The subdifferential of \(f\) at \(x = 1\) is \(\partial f(1) = \{1\}\).

**Step 3.** The optimality condition is \(0 \in \partial f(x) + N_C(x)\): at \(x = 1\), \(0 \in 1 + (-\infty, 0] = (-\infty, 1]\), which holds.

**Step 4.** At \(x = 2\) the normal cone is \(\{0\}\), so the condition would require \(0 \in \{1\}\), which fails.

**Answer.** \(x^\star = 1\), value \(1\).

**Check.** Every feasible \(x\) has \(|x| \ge 1\), and \(x = 1\) attains it, so the condition identified the right point.

## Derivation

For a convex \(f\) and a closed convex set \(C\), \(x^\star\) minimises \(f\) over \(C\) if and only if
\[
0 \in \partial f(x^\star) + N_C(x^\star),
\]
where \(N_C(x) = \{v : v^\top(z - x) \le 0 \ \forall z \in C\}\). The condition comes from the directional derivative: for every feasible direction \(d\), \(f'(x^\star; d) \ge 0\), and the support function of the subdifferential reproduces that derivative. With equality constraints written as \(h(x) = 0\) and inequality constraints \(g(x) \le 0\), the multipliers enter through \(0 \in \partial f + \sum \lambda_i \partial g_i + \sum \nu_j \partial h_j\) with \(\lambda_i \ge 0\) and \(\lambda_i g_i = 0\). The only change from the smooth case is that a set replaces a gradient.

### Common mistake

Requiring a single subgradient to vanish. On a kink the subdifferential is an interval or a set, and any member plus a normal direction may sum to zero; testing one arbitrarily chosen subgradient declares a correct optimum non-optimal.
