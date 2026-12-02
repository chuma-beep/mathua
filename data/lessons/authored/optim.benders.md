# Benders decomposition

Benders decomposition keeps the hard integer variables in a master and the continuous ones in a subproblem. Each subproblem solve adds a cut to the master.

## Complicating variables

Fixing the complicating variables leaves a subproblem that is easy to solve. Its optimal value is a function of the fixed variables.

## The cut

A subproblem dual supplies a supporting hyperplane of that value function. The master adds the hyperplane as one linear cut.

## The master sequence

The master minimises the cut model, then the subproblem evaluates the chosen point and adds another cut. The process ends when the model value meets the subproblem value.

To check your understanding, fix the master variables, evaluate the dual multipliers and compare the master value with the subproblem value.

The cuts are valid for every feasible master point. Feasibility cuts keep the master away from points where the subproblem has no solution.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(x + y\) subject to \(x + 2y \ge 4\), \(x \ge 0\), \(y \in \{0,1,2\}\).

**Step 1.** For fixed integer \(y\) the subproblem is \(x = \max(0, 4 - 2y)\), with cost \(x + y\).

**Step 2.** Enumerate: \(y = 0\) gives \(x = 4\), cost \(4\); \(y = 1\) gives \(x = 2\), cost \(3\); \(y = 2\) gives \(x = 0\), cost \(2\).

**Step 3.** So the optimum is \(y = 2\), \(x = 0\), value \(2\). Run Benders on the same instance.

**Step 4.** Master starts with no cuts and a lower bound of \(0\). Choose \(y = 0\). The subproblem returns \(x = 4\) with cost \(4\), so the upper bound becomes \(4\), and the dual of the subproblem is the multiplier \(1\) on the constraint, giving the optimality cut \(\theta \ge 4 - 2y\).

**Step 5.** Master now minimises \(y + \theta\) subject to \(\theta \ge 4 - 2y\) and \(y \in \{0,1,2\}\). Evaluating the three values gives \(y = 2\), \(\theta = 0\), cost \(2\). The subproblem confirms \(x = 0\) with cost \(2\), so the upper bound is \(2\), equal to the lower bound.

**Answer.** \(y = 2\), \(x = 0\), value \(2\), proved after two master solves.

**Check.** The cut is valid for every feasible \((x,y)\): for any \(y\), the best \(x\) costs \(4 - 2y\) when positive, so \(\theta\), which lower-bounds the subproblem cost, cannot fall below \(4 - 2y\).

## Derivation

Split the variables into integer \(y\) and continuous \(x\). For fixed \(y\) the subproblem is an LP in \(x\), whose value \(v(y)\) is convex piecewise linear in \(y\) when written through its dual: \(v(y) = \max\{b^\top \pi : A^\top \pi \le c,\ \pi \ge 0\}\) evaluated at the \(y\)-dependent right-hand side. Each dual vertex \(\pi\) gives a linear lower bound \(\theta \ge \pi^\top(b - By)\), an optimality cut. A subproblem that is infeasible for some \(y\) yields a feasibility cut instead. The master is a relaxation of the true problem with finitely many cuts, so it terminates in finitely many iterations for a finite integer set.

### Common mistake

Adding a cut derived from a subproblem that was solved to the wrong tolerance, or adding the cut without the constant term. A cut that is optimistic lets the master choose a \(y\) whose true cost exceeds the claimed bound, and the algorithm then reports a value it never achieved.
