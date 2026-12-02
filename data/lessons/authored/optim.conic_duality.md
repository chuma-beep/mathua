# Duality over cones

Cone programs have a dual built from the dual cone. The pairing reproduces weak duality and complementary slackness with a cone in place of the nonnegative orthant.

## The dual cone

The dual cone holds every vector whose inner product with every member of the original cone is nonnegative. For the nonnegative orthant it is the orthant itself.

## Weak duality for cones

Any dual feasible point bounds the primal value from below. The proof is one inner-product inequality and does not depend on the cone being polyhedral.

## Complementarity

At an optimum the product of each cone variable and its dual slack is zero. The statement is the same as in linear programming, with the cone product replacing the scalar one.

To check your understanding, take the inner product with each generator, evaluate the dual objective and multiply the variable by its slack.

The dual cone is the only new object. Once it is known, the algebra of linear programming carries over unchanged.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Primal: minimise \(x_2\) subject to \(-x_1 = -3\) and \((x_1,x_2) \in Q^2\).

**Step 1.** The cone constraint says \(x_1 \ge |x_2| \ge 0\), and the equality fixes \(x_1 = 3\), so \(|x_2| \le 3\).

**Step 2.** Minimising \(x_2\) over \([-3,3]\) gives \(x_2 = -3\).

**Answer.** \(x^\star = (3,-3)\), value \(-3\).

**Step 3.** Form the dual. With \(c = (0,1)\), \(A = (-1,0)\), \(b = -3\), the dual is \(\max -3y\) subject to \(c - A^\top y = (y,1) \in Q^2\).

**Step 4.** \((y,1) \in Q^2\) requires \(y \ge |1| = 1\). So the dual value is \(-3y\), maximised at \(y = 1\), giving \(-3\).

**Check.** Primal and dual values agree, so \(y = 1\) certifies optimality. The point \((3,-3)\) sits on the boundary of the cone with \(x_1 = |x_2|\), as a nonzero optimal solution of a conic program must when the dual slack is in the interior.

## Derivation

The conic Lagrangian is \(L(x,y) = c^\top x + y^\top(b - Ax)\). Minimising over \(x \in K\) is finite only when \(c - A^\top y\) lies in the dual cone
\[
K^* = \{s : s^\top x \ge 0\ \text{for all } x \in K\},
\]
in which case the minimum is \(b^\top y\). The dual is therefore \(\max\{b^\top y : A^\top y + s = c,\ s \in K^*\}\). For \(K = Q^n\) we have \(K^* = K\); for the orthant the dual cone is itself; for the PSD cone it is itself. Strong duality holds under a Slater-type condition, for example a strictly feasible primal point when the cone has nonempty interior.

### Common mistake

Using \(s = c - A^\top y \ge 0\) as the dual conic condition for every cone. That is the orthant's membership test; for \(Q^n\) the test is \(s_0 \ge \|s_{1:}\|\), and applying the orthant test gives a different, generally wrong, dual.
