# Second-order cone programs

The second-order cone in n dimensions holds the pairs of a scalar and a vector whose norm is at most the scalar. Optimisation over it models norms, robust constraints and trust regions.

## The cone

Membership is a norm inequality. The cone is convex, pointed and self-dual, and its boundary is a curved surface rather than a facet.

## The dual

The dual cone is the same cone. A dual pair has a scalar at least as large as the norm of its vector, and the complementarity product is the scalar product minus the vector inner product.

## A simple model

Minimising a scalar subject to a norm bound and a linear relation is a second-order cone program. The optimal scalar is the norm of the point the relation fixes.

To check your understanding, test a point for membership, write a dual pair and fix the linear relation.

A second-order cone program is a linear objective over norm bounds, solved by the same machinery as linear programming.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \((x-5)^2\) as a second-order cone program.

**Step 1. Introduce the epigraph variable.** Minimise \(t\) subject to \((x-5)^2\le t\).

**Step 2. Write the cone condition.** The inequality is equivalent to \(\|(2(x-5),\,t-1)\|\le t+1\), which is a second-order cone constraint in the variables \((x,t)\).

**Step 3. Solve.** The left side is zero at \(x=5\), and then \(t\ge0\), so the optimum is \(t=0\).

**Answer.** The minimum value is \(0\) at \(x=5\), matching the original problem.

**Check.** The constraint needs \(t\ge-1\), and at \(x=5\) the condition is \(\|(0,t-1)\|\le t+1\), which holds for every \(t\ge-1\) and is tight at \(t=0\).

## Theorem

A second-order cone constraint \((t,u)\) with \(\|u\|\le t\) is convex, and every convex quadratic constraint \(\|Ax+b\|^2\le c^\top x+d\) can be written in that form by introducing the epigraph variable and a square root. The reformulation is exact, not a relaxation.

### Common mistake

Writing \(\|u\|\le t\) without requiring \(t\ge0\). The cone condition includes it automatically, but a hand-written reformulation that drops it admits points with negative \(t\).
