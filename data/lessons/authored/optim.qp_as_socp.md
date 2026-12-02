# Convex quadratics as cone programs

A convex quadratic becomes a second-order cone constraint once a square root is moved into a norm. The move is exact when the quadratic is positive semidefinite.

## The epigraph step

For a positive definite matrix the quadratic form is a squared norm under its square root. Bounding the quadratic by t is then the same as bounding that norm by the square root of t.

## The rotated cone

A product of two nonnegative scalars and a squared norm forms a rotated cone. It turns a term such as s squared over t into a single cone membership.

## When the reformulation is exact

The cone form represents the same feasible set when the matrix is positive semidefinite. An indefinite matrix has no such representation, because its quadratic takes both signs.

To check your understanding, introduce one epigraph variable per quadratic, multiply the two scalars and check the smallest eigenvalue.

Check positive semidefiniteness before writing the cone. A factor of the matrix supplies the norm, and the bound supplies the right-hand side.

## Worked example

Minimise \(x_1^2 + x_2^2\) subject to \(x_1 + x_2 = 1\).

**Step 1.** Factor the quadratic matrix \(Q = 2I\) as \(Q = LL^\top\) with \(L = \sqrt{2}\,I\), so \(x^\top Q x = \|L^\top x\|^2 = 2x_1^2 + 2x_2^2\).

**Step 2.** Since the reported objective is half of that, the problem is \(\min \tfrac12 \|L^\top x\|^2\) subject to the equality.

**Step 3.** By symmetry the minimiser has \(x_1 = x_2 = \tfrac12\).

**Answer.** \(x = (0.5, 0.5)\) with optimal value \(0.25 + 0.25 = 0.5\).

**Check.** Cauchy-Schwarz gives \((x_1 + x_2)^2 \le 2(x_1^2 + x_2^2)\), so \(x_1^2 + x_2^2 \ge 1/2\), and the value \(1/2\) is attained.

## Derivation

For \(Q \succ 0\) write \(Q = LL^\top\) and complete the square:
\[
\tfrac12 x^\top Q x + c^\top x
= \tfrac12 \left\| L^\top x + L^{-1} c \right\|^2 - \tfrac12 c^\top Q^{-1} c .
\]
The last term is a constant, so \(\tfrac12 x^\top Qx + c^\top x \le t\) is equivalent to
\[
\left\| L^\top x + L^{-1} c \right\| \le \sqrt{2t + c^\top Q^{-1} c},
\]
which is one rotated second-order cone constraint. An equality \(Ax = b\) is two linear inequalities, and each linear inequality \(a^\top x \le b\) is the cone constraint \((b - a^\top x, 0) \in Q^1\). Every convex QP is therefore expressible with SOCP cones and no semidefinite variable.

### Common mistake

Dropping the constant \(-\tfrac12 c^\top Q^{-1}c\). The cone constraint is unchanged, but the reported optimal value is then wrong by that amount, which shows up as a solver value that disagrees with a direct evaluation of the objective.
