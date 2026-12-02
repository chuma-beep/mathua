# Active and inactive constraints

At a solution some inequalities hold with equality and the rest have room left. The ones with zero slack are **active**, and they are the only ones that can carry a positive multiplier. That single fact is what makes the KKT system finite: the active set is a guess about which equalities describe the boundary you are standing on.

The convention throughout is the standard one for minimisation. Write every constraint as

\[
g_i(x) \le 0, \qquad i = 1, \dots, m,
\]

with no sign flips hidden in the definition of \(g_i\), and take multipliers \(\lambda_i \ge 0\). The Lagrangian is

\[
L(x, \lambda) = f(x) + \sum_{i=1}^m \lambda_i g_i(x).
\]

If a constraint is written the other way, as \(h_i(x) \ge 0\), then \(g_i = -h_i\) and the multiplier changes sign with it. Statements about the sign of a multiplier are meaningless until the convention is fixed.

## Identifying active constraints

A constraint \(g_i\) is **active** at \(x\) when \(g_i(x) = 0\), and **inactive** when \(g_i(x) < 0\). A solver compares \(g_i(x)\) with zero using an absolute tolerance, because floating-point arithmetic rarely produces an exact zero.

The KKT conditions for a local minimum of a differentiable problem are

\[
\nabla f(x) + \sum_{i=1}^m \lambda_i \nabla g_i(x) = 0, \qquad
g_i(x) \le 0, \qquad \lambda_i \ge 0, \qquad \lambda_i g_i(x) = 0 .
\]

The last condition is **complementary slackness**. It says exactly what the opening paragraph claimed: if \(g_i(x) < 0\) then \(\lambda_i = 0\), and if \(\lambda_i > 0\) then \(g_i(x) = 0\). Turning that around, a positive multiplier on an inactive constraint is a contradiction, not a margin of error.

These conditions are necessary only under a constraint qualification. The one used most often is **linear independence constraint qualification** (LICQ): at the candidate \(x\), the gradients \(\nabla g_i(x)\) of the active constraints are linearly independent. Without it the stationarity equation may have no solution at a true optimum, or infinitely many.

**Example (a degenerate feasible set).** In one variable, minimise \(x\) subject to \(x \ge 0\) and \(x \le 0\). In the \(g_i \le 0\) convention the constraints are \(g_1(x) = -x \le 0\) and \(g_2(x) = x \le 0\). The only feasible point is \(0\), and both constraints are active there. Their gradients are \(-1\) and \(1\), which are dependent, so LICQ fails. Stationarity reads \(1 - \lambda_1 + \lambda_2 = 0\), which has infinitely many nonnegative solutions. The optimum is still \(0\), but the multipliers do not identify which constraint is responsible, and an active-set method that assumes uniqueness will be unstable here.

## Testing a candidate

The active-set idea is to guess which inequalities are equalities, solve the resulting equality-constrained problem, then check the guess. Concretely:

1. Choose a set \(A\) of constraints believed active, and treat \(g_i(x) = 0\) for \(i \in A\).
2. Solve \(\nabla f(x) + \sum_{i \in A} \lambda_i \nabla g_i(x) = 0\) together with those equalities.
3. Require \(\lambda_i \ge 0\) for \(i \in A\) and \(g_i(x) \le 0\) for \(i \notin A\). If a multiplier comes out negative, that constraint does not belong in \(A\); if an inactive constraint is violated, add it.

Step 2 presumes LICQ. If the active gradients are dependent, the linear system for the multipliers is singular and the test cannot be applied as stated.

**Example (a linear program solved by hand).** Minimise

\[
f(x,y) = -x - y
\]

subject to

\[
x + 2y \le 4, \qquad 2x + y \le 5, \qquad x \ge 0, \qquad y \ge 0 .
\]

Write the last two as \(-x \le 0\) and \(-y \le 0\). The two resource lines meet where \(x + 2y = 4\) and \(2x + y = 5\). Subtracting the second equation from twice the first gives \(3y = 3\), so \(y = 1\) and \(x = 2\); the intersection is \((2,1)\) and it is feasible. The feasible region is the quadrilateral with vertices \((0,0)\), \((5/2,0)\), \((2,1)\) and \((0,2)\). Each of these is the intersection of two boundary lines. Two other pairwise intersections are not vertices of the feasible region: \((4,0)\), where \(x + 2y = 4\) meets \(y = 0\), violates \(2x + y \le 5\), and \((0,5)\), where \(2x + y = 5\) meets \(x = 0\), violates \(x + 2y \le 4\). The objective values at the four feasible vertices are \(0\), \(-5/2\), \(-3\) and \(-2\), so the minimum is \(-3\) at \((2,1)\), where both resource constraints are active.

At \((2,1)\) both resource constraints are active and both bounds are inactive. Stationarity is

\[
\begin{pmatrix} -1 \\ -1 \end{pmatrix}
+ \lambda_1 \begin{pmatrix} 1 \\ 2 \end{pmatrix}
+ \lambda_2 \begin{pmatrix} 2 \\ 1 \end{pmatrix} = 0,
\]

whose solution is \(\lambda_1 = \lambda_2 = 1/3\), positive as required. Complementary slackness holds because the inactive bounds carry multiplier zero. LICQ holds because the two active gradients \((1,2)\) and \((2,1)\) are independent.

## Counting active inequalities

In \(n\) variables, LICQ allows at most \(n\) active constraints with positive multipliers: more than \(n\) independent gradients cannot exist in \(\mathbb{R}^n\). A **vertex** of a polyhedron in \(\mathbb{R}^n\) is a point where \(n\) independent constraints are active, which is why vertices are computed by solving \(n\) equations in \(n\) unknowns. In two dimensions a vertex has two active constraints, an edge has one, and an interior point has none.

When more than \(n\) constraints are active at the same point the vertex is **degenerate**. Then the gradients are dependent by counting, LICQ fails, and the multipliers need not be unique. Degeneracy is not a rare pathology in practice: redundant constraints, duplicated rows and constraints that meet at a point all produce it, and it is the usual reason an active-set solver stalls or cycles.

**Proposition (KKT sufficiency for a convex problem).** Suppose \(f\) and the \(g_i\) are convex and differentiable, \(x^*\) is feasible, and there are \(\lambda_i \ge 0\) satisfying stationarity and complementary slackness:

\[
\nabla f(x^*) + \sum_i \lambda_i \nabla g_i(x^*) = 0, \qquad \lambda_i g_i(x^*) = 0 \quad \text{for every } i.
\]

Then \(x^*\) is a global minimiser of \(f\) over the feasible set.

*Proof.* For fixed \(\lambda\), the Lagrangian \(L(\cdot, \lambda)\) is convex, and its gradient vanishes at \(x^*\), so \(x^*\) minimises \(L(\cdot, \lambda)\) over all of \(\mathbb{R}^n\). For any feasible \(x\), the inequalities \(g_i(x) \le 0\) and the signs \(\lambda_i \ge 0\) give \(\lambda_i g_i(x) \le 0\), hence \(L(x, \lambda) \le f(x)\). Therefore

\[
f(x) \ge L(x, \lambda) \ge L(x^*, \lambda) = f(x^*) + \sum_i \lambda_i g_i(x^*) = f(x^*),
\]

where the last equality is complementary slackness. Every feasible \(x\) has \(f(x) \ge f(x^*)\), so \(x^*\) is a global minimiser. \(\square\)

Stationarity alone is not enough, and complementary slackness cannot be derived from it. Minimise \(f(x) = -x\) subject to \(g(x) = x - 1 \le 0\), and test \(x^* = 0\). The point is feasible, and stationarity reads \(-1 + \lambda = 0\), so \(\lambda = 1 \ge 0\). But \(\lambda g(x^*) = 1 \cdot (-1) = -1 \ne 0\), and \(x^* = 0\) is not optimal because \(x = 1\) is feasible with \(f(1) = -1 < 0\). The missing hypothesis is complementary slackness itself. At a true optimum a constraint qualification supplies multipliers that satisfy it, but a stationary pair alone does not.

The proof also shows why the sign convention matters: with \(g_i \ge 0\) and nonnegative multipliers the stationarity equation would have the opposite sign. One convention, used consistently, is what makes the algebra checkable.

So the active set is the bridge between an inequality-constrained problem and an equality-constrained one. Finding it is most of the work, LICQ is what licenses the equality solve, and complementary slackness is the certificate that the guess was right.

## Worked example

Minimise \((x-2)^2+(y-2)^2\) subject to \(x+y\le3\), \(x,y\ge0\).

**Step 1. Try the unconstrained point.** \((2,2)\) gives the value \(0\) but \(2+2=4>3\), so it is infeasible.

**Step 2. Guess the active set.** Only \(x+y=3\) can be active at the projection.

**Step 3. Solve with that constraint.** Minimise \((x-2)^2+(y-2)^2\) on \(x+y=3\): the closest point to \((2,2)\) on that line is \((1.5,1.5)\), with value \(0.5\).

**Step 4. Check the multiplier sign.** With \(L=(x-2)^2+(y-2)^2+\mu(x+y-3)\), stationarity gives \(2(x-2)=-\mu\) and \(2(y-2)=-\mu\), so \(x=y=1.5\) and \(\mu=1>0\).

**Answer.** The constraint \(x+y\le3\) is active, \(x\ge0\) and \(y\ge0\) are inactive, and the minimum is \(0.5\).

**Check.** The multiplier is positive, which is exactly the condition that the constraint is pushing the solution in the direction it resists.

## Theorem

At a KKT point, an inequality with a strictly positive multiplier must be active, and one with a strictly positive slack must have a zero multiplier. The second fact is what makes an active-set method able to drop constraints it guessed wrongly.

### Common mistake

Treating an inactive constraint as having a negative multiplier. The multiplier of an inactive constraint is zero, so a negative value means the active set was guessed wrongly.
