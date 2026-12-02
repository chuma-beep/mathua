# Logarithmic barrier method

A barrier method turns a constrained problem into a sequence of unconstrained ones. Each unconstrained problem is finite only strictly inside the feasible region, so the iterates never touch the boundary, and the sequence of minimisers approaches the constrained optimum as the barrier weakens. The method needs more than a boundary repulsion to be correct: the constraint signs must be fixed, a strictly feasible point must exist and the barrier parameter must go to zero.

## The barrier objective

Write the problem with inequality constraints in the form

\[
\min f(x) \quad \text{subject to} \quad g_i(x) \le 0,\ i = 1,\dots,m .
\]

For this sign convention the slack of constraint \(i\) is \(-g_i(x)\), which is positive exactly at strictly feasible points. The logarithmic barrier objective is

\[
\varphi_\mu(x) = f(x) - \mu \sum_{i=1}^{m} \log\big(-g_i(x)\big), \qquad \mu > 0,
\]

with domain \(\{x : g_i(x) < 0 \text{ for all } i\}\). The sign is part of the definition. With constraints written as \(g_i(x) \ge 0\) the slack is \(g_i\) and the term is \(-\mu \sum \log g_i\); writing \(-g_i\) under a \(g_i \ge 0\) convention flips the feasible set and silently makes the barrier finite where the constraint is violated.

The logarithmic term tends to \(+\infty\) as any slack tends to zero, so a minimiser of \(\varphi_\mu\) cannot approach the boundary too closely at fixed \(\mu\). Two points matter here. The barrier is finite only at strictly feasible points, so the domain is the open feasible region, not its closure. And the repulsion is relative to \(\mu\): a large \(\mu\) keeps the iterate well inside, a small \(\mu\) allows it close to the boundary while still keeping it interior.

## The central path

For each \(\mu > 0\), let \(x_\mu\) minimise \(\varphi_\mu\). The set \(\{x_\mu : \mu > 0\}\) is the central path. It is characterised by the stationarity condition

\[
\nabla f(x_\mu) + \mu \sum_{i=1}^{m} \frac{\nabla g_i(x_\mu)}{-g_i(x_\mu)} = 0 .
\]

Decreasing \(\mu\) and re-minimising, starting from the previous \(x_\mu\), traces the path toward the boundary and toward the constrained solution. The warm start is why the method is practical: each new subproblem begins near its own solution.

**Example.** Minimise \(x\) subject to \(x \ge 1\), that is \(g(x) = 1 - x \le 0\). The barrier objective is

\[
\varphi_\mu(x) = x - \mu \log(x-1), \qquad x > 1 ,
\]

and \(\varphi_\mu'(x) = 1 - \mu/(x-1)\). Setting this to zero gives \(x - 1 = \mu\), so

\[
x_\mu = 1 + \mu .
\]

The path is the ray starting at \(2\) for \(\mu = 1\) and moving to \(1\) as \(\mu \to 0\). The objective value at the barrier point is \(1 + \mu\), while the constrained minimum is \(1\), so the objective gap equals \(\mu\) exactly. This is the gap bound in its smallest possible instance.

## Strict feasibility and the gap bound

**The assumption.** A point \(\bar x\) with \(g_i(\bar x) < 0\) for every \(i\) is strictly feasible, and its existence is Slater's condition. Without such a point the barrier domain is empty and no subproblem has a solution. Strict feasibility also keeps every slack \(-g_i(x_\mu)\) positive, so the multipliers \(\lambda_i = \mu/(-g_i(x_\mu))\) below are finite. The gap argument itself uses convexity and weak duality and needs no separate constraint qualification. For affine constraints the strict-feasibility condition weakens to feasibility, but for nonlinear constraints it cannot be dropped: two constraints that touch only at a single point have a nonempty feasible set and an empty barrier domain.

**The derivation.** At \(x_\mu\), define \(\lambda_i = \mu / (-g_i(x_\mu)) > 0\). The stationarity condition becomes

\[
\nabla f(x_\mu) + \sum_{i=1}^{m} \lambda_i \nabla g_i(x_\mu) = 0 ,
\]

which is the KKT stationarity condition for the original problem, with nonnegative multipliers. Complementary slackness holds in the scaled form

\[
\lambda_i \big(-g_i(x_\mu)\big) = \mu \quad \text{for each } i .
\]

The Lagrange dual function at these multipliers is

\[
d(\lambda) = \min_x \Big( f(x) + \sum_i \lambda_i g_i(x) \Big).
\]

For fixed \(\lambda\), the Lagrangian is convex, and its gradient at \(x_\mu\) is \(\nabla f(x_\mu) + \sum_i \lambda_i \nabla g_i(x_\mu) = 0\). Hence \(x_\mu\) minimises the Lagrangian over all \(x\), not merely over the feasible set, and the minimum is attained at \(x_\mu\). Therefore

\[
d(\lambda) = f(x_\mu) + \sum_i \lambda_i g_i(x_\mu) = f(x_\mu) - \sum_i \lambda_i \big(-g_i(x_\mu)\big) = f(x_\mu) - m\mu .
\]

Weak duality gives \(d(\lambda) \le f^\star\) for every \(\lambda \ge 0\), and here the inequality points from the dual value up to the primal optimum. Combining the equality with weak duality gives

\[
f(x_\mu) - m\mu = d(\lambda) \le f^\star,
\]

which rearranges to

\[
f(x_\mu) - f^\star \le m\mu .
\]

The bound is what makes the stopping rule meaningful: to guarantee an objective error below a tolerance, choose \(\mu\) below tolerance divided by the number of inequalities. It does not bound the distance to an optimal point, and it does not bound constraint violation in a form that is independent of the problem.

**When the method applies.** The standard guarantee needs \(f\) and the \(g_i\) convex and twice differentiable, a strictly feasible starting point and an attained minimiser of each barrier subproblem. Convexity is what makes each subproblem's local minimiser global and what makes the dual bound an optimality certificate. If the objective is unbounded below on the feasible set, the barrier objectives are unbounded too and the path does not exist. As \(\mu\) becomes very small the Hessian of the barrier becomes badly conditioned near active constraints, so the last iterations are the most delicate numerically; that is a conditioning fact, not a failure of the theory.

A practical method therefore alternates two guarantees. The barrier keeps every iterate strictly feasible, so intermediate answers are at least admissible. The gap bound converts the current parameter into a certificate on objective accuracy. Neither statement says the iterates are close to the solution in norm, and neither survives dropping strict feasibility.

## Worked example

Approximate "minimise \(x\) subject to \(x\ge1\)" with the logarithmic barrier.

**Step 1. Write the barrier objective.** \(x-\tfrac1t\ln(x-1)\) for \(x>1\).

**Step 2. Differentiate.** \(1-\tfrac{1}{t(x-1)}=0\), so \(x=1+\tfrac1t\).

**Step 3. Evaluate at two parameters.** At \(t=10\), \(x=1.1\) and the value is \(1.1-\tfrac{2.3026}{10}=0.870\). At \(t=100\), \(x=1.01\) and the value is \(1.01-\tfrac{4.605}{100}=0.964\).

**Answer.** The barrier minimiser approaches the constrained solution from above, with a gap of \(1/t\).

**Check.** The gap \(f_t-f^*=\tfrac1t+\tfrac1t\ln t\) at \(t=10\) is \(0.1+0.230=0.330\), and indeed \(1.1\) exceeds the value \(1\) by \(0.1\) while the barrier term subtracts \(0.230\).

## Theorem

For a convex problem with a strictly feasible point, the barrier minimiser exists for every \(t>0\), is strictly feasible, and its objective value exceeds the optimum by at most \(m/t\), where \(m\) is the number of inequality constraints.

### Common mistake

Starting the barrier method outside the feasible set. The logarithm is undefined there, so every iterate has to be strictly feasible from the first step.
