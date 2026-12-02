# The epsilon-constraint method

The epsilon-constraint method keeps one objective and turns the others into bounds. Sweeping the bounds traces the front, including nonconvex parts.

## The idea

One objective is minimised while every other objective is constrained below a bound. The result is Pareto optimal when the bound is tight.

## Choosing epsilon

A tight bound can make the problem infeasible. A loose bound returns a dominated point, so the useful range lies between the extremes.

## Feasibility

Each sweep solves a constrained problem, and feasibility is checked before optimality. An infeasible bound is information about the front rather than a failure.

To check your understanding, fix one objective, test a tight bound and check the bounds.

The epsilon-constraint method trades a weight sweep for a sequence of constrained solves.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f_2(x)=(x-2)^2\) subject to \(f_1(x)=x\le\epsilon\) on \([0,2]\), for \(\epsilon=1\).

**Step 1. Apply the bound.** The unconstrained minimiser \(x=2\) violates the bound, so the best feasible point is \(x=1\).

**Step 2. Evaluate.** \(f_2(1)=1\).

**Step 3. Sweep.** At \(\epsilon=0.5\) the answer is \(f_2=2.25\); at \(\epsilon=1.5\) it is \(0.25\); at \(\epsilon=2\) it is \(0\).

**Answer.** The sweep produces the front, including points no weighted sum can reach.

**Check.** At \(\epsilon=0\) the point \((0,4)\) is obtained, which a finite weight cannot reach except in the limit.

## Theorem

For every Pareto optimal point there is an epsilon vector whose epsilon-constraint problem has it as a solution, provided the problem is feasible at that vector. The method therefore covers the whole front, convex or not, at the cost of one solve per sample.

### Common mistake

Tightening epsilon past feasibility. When the bound excludes the feasible set the subproblem is infeasible, and that says nothing about the original problem.
