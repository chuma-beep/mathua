# Semidefinite relaxations

A quadratic program in a vector becomes linear in a matrix once the vector is lifted. Dropping the rank-one condition leaves a semidefinite program that bounds the original.

## The lift

The product of the vector with itself is a symmetric matrix of rank one. Every quadratic form in the vector becomes a linear function of that matrix.

## Why the relaxation is looser

The lifted matrix is required only to be positive semidefinite, not rank one. That larger set contains the original points, so its optimum can only improve.

## Recovering a vector

A rank-one solution factorises back into a vector. A higher-rank solution needs rounding, and the rounding step is where the approximation factor enters.

To check your understanding, count the entries of a symmetric matrix, take the trace of the lifted matrix and check the leading minors.

The lift replaces a nonconvex rank condition with a convex cone condition. The price is a gap between the relaxed value and the true one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Maximise \(x_1 x_2\) subject to \(x_1^2 + x_2^2 = 1\).

**Step 1.** The objective is indefinite as a function of \(x\), so this is not a convex problem. Substitute \(X = xx^\top\). Then \(x_1x_2 = X_{12}\) and \(x_1^2 + x_2^2 = \operatorname{tr} X\).

**Step 2.** Relax "\(X = xx^\top\) for some \(x\)" to "\(X \succeq 0\)", keeping \(\operatorname{tr} X = 1\).

**Step 3.** For any \(X \succeq 0\) with trace one, \(X_{12} \le \tfrac12 (X_{11} + X_{22}) = \tfrac12\), since \((X_{11} - X_{22})^2 + 4X_{12}^2 \le (X_{11}+X_{22})^2\) for a positive semidefinite \(2 \times 2\) matrix.

**Step 4.** The bound \(\tfrac12\) is attained by \(X = \begin{pmatrix} 1/2 & 1/2 \\ 1/2 & 1/2 \end{pmatrix}\), which is rank one: \(X = uu^\top\) with \(u = (1/\sqrt2, 1/\sqrt2)\).

**Answer.** Maximum \(\tfrac12\) at \(x = (1/\sqrt2, 1/\sqrt2)\).

**Check.** \(x_1^2 + x_2^2 = \tfrac12 + \tfrac12 = 1\) and \(x_1x_2 = \tfrac12\).

## Derivation

A quadratic form is linear in the matrix \(xx^\top\): \(x^\top A x = \operatorname{tr}(A\, xx^\top)\). So a quadratically constrained quadratic program becomes linear in \(X\) once \(X = xx^\top\) is imposed. The only non-convex part is the rank-one condition, and dropping it leaves the SDP relaxation
\[
\min\ \operatorname{tr}(A_0 X)\quad \text{s.t.}\quad \operatorname{tr}(A_i X) \le b_i,\ X \succeq 0 .
\]
The relaxation is always a lower bound on a minimisation, and equality holds whenever an optimal \(X\) happens to have rank one. When it does not, a rank-one point is extracted by rounding, and the approximation ratio depends on the structure of the problem.

### Common mistake

Reporting the SDP value as the answer to the original problem. Without a rank-one certificate the relaxation only bounds the optimum, and the gap can be strict.
