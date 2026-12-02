# Linear programs as cone programs

A linear program is already conic: its variables live in a cone whose only member is a ray. The reformulation matters because one cone solver can then read both models.

## A linear program in conic form

Each free variable becomes the difference of two nonnegative entries, and each slack becomes a nonnegative entry of its own. The whole vector sits in the nonnegative orthant, which is a cone.

## The scalar cone

A one-dimensional second-order cone holds every scalar t with t at least the norm of an empty vector, so every nonnegative number qualifies. This is why a linear program is a special second-order cone program.

## What the reformulation buys

The conic form exposes which constraints are conic and which are linear. A solver can then share one Newton system across both kinds and reuse the same infeasibility certificate.

To check your understanding, split each free variable into two nonnegative parts, compare the scalar with the norm of the empty tail and count original constraints.

Treat the nonnegative orthant as the base cone. A linear model is then a cone program with no nonlinear cone block, which is the cheapest case to solve.

## Worked example

Minimise \(2x_1 + 3x_2\) subject to \(x_1 + x_2 = 5\) and \(x_1, x_2 \ge 0\).

**Step 1.** Write each non-negativity as a one-dimensional second-order cone constraint. The cone \(Q^1 = \{(t,u) : t \ge |u|\}\) is exactly the set \(t \ge 0\) with \(u = 0\).

**Step 2.** Substitute the equality: \(x_2 = 5 - x_1\), so the objective is \(2x_1 + 3(5 - x_1) = 15 - x_1\).

**Step 3.** The objective decreases as \(x_1\) grows, and \(x_2 \ge 0\) gives \(x_1 \le 5\). The optimum is \(x_1 = 5\), \(x_2 = 0\).

**Answer.** \(x = (5, 0)\) with optimal value \(10\).

**Check.** The constraint holds: \(5 + 0 = 5\). Any feasible point has \(2x_1 + 3x_2 \ge 2x_1 + 2x_2 = 10\), so \(10\) is a lower bound that is attained.

## Derivation

A linear program \( \min\{c^\top x : Ax = b,\ x \ge 0\} \) is a cone program with \(K = \mathbb{R}^n_+\). The cone is the Cartesian product of \(n\) copies of \(Q^1\), because \(x_i \ge 0\) if and only if
\[
\left(\frac{x_i + 1}{2},\ \frac{x_i - 1}{2}\right) \in Q^1 .
\]
Indeed \(t \ge |u|\) reads \((x_i+1)/2 \ge |x_i-1|/2\), which holds exactly when \(x_i + 1 \ge |x_i - 1|\). For \(x_i \ge 0\) the right side is \(x_i - 1\); for \(x_i < 0\) it is \(1 - x_i\), and the inequality fails. So the affine image of the cone is the non-negative orthant, and the LP is an SOCP whose cones have dimension one. No generality is lost by asking an SOCP solver to accept it.

### Common mistake

Assuming the reformulation needs a square root of the objective. An LP becomes an SOCP by rewriting the orthant, not by adding the norm \(\|x\|_2\): that would change the feasible set and with it the optimum.
