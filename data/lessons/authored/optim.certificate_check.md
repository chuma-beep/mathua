# Checking a dual certificate

A dual certificate is a short proof that a proposed point is optimal. Checking it costs one residual evaluation instead of a full solve.

## What a certificate proves

A feasible dual point with the same value as the primal point proves both are optimal. The certificate is the dual point together with that equality.

## The residual test

Stationarity is a residual that must vanish and a dual feasibility condition that must hold. A nonzero residual or a violated sign rejects the certificate.

## Reading a failure

A small but nonzero residual points at the stationarity row that is wrong. A violated sign points at a constraint whose multiplier has the wrong direction.

To check your understanding, form the stationarity expression, check every multiplier and compare the primal and dual values.

The check is cheap because it evaluates a candidate rather than searching for one. It is the last step of many conic solvers.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Primal: minimise \(x_1 + x_2\) subject to \(x_1 + x_2 \ge 2\) with \(x \ge 0\). Claimed optimum \(x^\star = (2,0)\) with value \(2\).

**Step 1.** Put the problem in the form \(\min c^\top x\) with \(Ax \ge b\), \(x \ge 0\): here \(c = (1,1)\), \(A = (1,1)\), \(b = 2\).

**Step 2.** The dual is \(\max 2y\) subject to \(y \le 1\), \(y \le 1\) and \(y \ge 0\), coming from \(A^\top y \le c\).

**Step 3.** Take \(y = 1\). It is dual feasible because \(1 \le 1\) and \(1 \ge 0\).

**Step 4.** Dual value \(2 \cdot 1 = 2\) equals the primal value \(2\).

**Answer.** The certificate \(y = 1\) proves optimality of \(x^\star = (2,0)\).

**Check.** Complementary slackness holds: the constraint \(x_1 + x_2 \ge 2\) is tight at \(x^\star\), and \(y > 0\); the dual slack \(c - A^\top y = (0,0)\) is zero, so no primal variable with a positive value is priced below its cost.

## Derivation

Weak duality gives \(c^\top x \ge b^\top y\) for every primal feasible \(x\) and dual feasible \(y\): from \(Ax \ge b\), \(y \ge 0\) we get \(y^\top A x \ge y^\top b\), and from \(A^\top y \le c\), \(x \ge 0\) we get \(c^\top x \ge y^\top A x\). Chaining gives the bound. If a primal feasible point and a dual feasible point have equal values, both are optimal, because neither side can improve without violating the bound. So an optimality certificate is a pair of feasible points with no gap, not a claim about them.

### Common mistake

Checking only that the dual point is feasible and then declaring optimality. Feasibility alone gives a bound; the equality of values, or a zero duality gap, is what closes the argument.
