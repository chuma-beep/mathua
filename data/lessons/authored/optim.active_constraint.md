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

Write the last two as \(-x \le 0\) and \(-y \le 0\). The first two resource lines meet where \(x + 2y = 4\) and \(2x + y = 5\), which gives \(x = y = 2\) and then \(x + 2y = 6 > 4\), so that intersection is infeasible. The vertices of the feasible region are \((0,0)\), \((2.5, 0)\), and the two intersections of a resource line with an axis: \((4, 0)\) is infeasible because \(2(4) + 0 = 8 > 5\); on \(x + 2y = 4\) with \(y = 0\) we get \((4,0)\) again, so the relevant vertex there is where \(x = 0\), namely \((0,2)\); and the intersection of the two resource lines with each other is infeasible. Checking the feasible vertices gives values \(0\), \(-2.5\), \(-2\), and the best is at \((2,1)\): \(x + 2y = 4\), \(2x + y = 5\), objective \(-3\).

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

**Proposition (complementary slackness for a convex problem).** Suppose \(f\) and the \(g_i\) are convex and differentiable, \(x^*\) is feasible, and there are \(\lambda_i \ge 0\) with \(\nabla f(x^*) + \sum_i \lambda_i \nabla g_i(x^*) = 0\). Then \(\lambda_i g_i(x^*) = 0\) for every \(i\).

*Proof.* Convexity gives \(L(x, \lambda) \ge L(x^*, \lambda) + \nabla_x L(x^*, \lambda)^{\mathsf T}(x - x^*)\) for every \(x\), and the gradient term vanishes at \(x^*\), so \(x^*\) minimises \(L(\cdot, \lambda)\) over all \(x\). In particular

\[
f(x^*) = L(x^*, \lambda) - \sum_i \lambda_i g_i(x^*) \ge f(x^*) - \sum_i \lambda_i g_i(x^*),
\]

because \(L(x^*, \lambda) \ge L(x^*, \lambda)\). Hence \(\sum_i \lambda_i g_i(x^*) \ge 0\). Each summand is nonpositive, since \(\lambda_i \ge 0\) and \(g_i(x^*) \le 0\), so the only way the sum can be nonnegative is that every summand is zero. Therefore \(\lambda_i g_i(x^*) = 0\) for each \(i\). \(\square\)

The proof also shows why the sign convention matters: with \(g_i \ge 0\) and nonnegative multipliers every summand would be nonnegative and the conclusion would be immediate but the stationarity equation would have the opposite sign. One convention, used consistently, is what makes the algebra checkable.

So the active set is the bridge between an inequality-constrained problem and an equality-constrained one. Finding it is most of the work, LICQ is what licenses the equality solve, and complementary slackness is the certificate that the guess was right.
