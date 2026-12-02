# Testing cone membership

A second-order cone holds a scalar and a vector when the scalar dominates the vector's norm. Membership is a square-root comparison, so it is cheap to evaluate.

## The second-order cone

The cone is the set of pairs whose first entry is at least the Euclidean norm of the remaining entries. It is convex, pointed and closed under positive scaling.

## Testing a point

Square both sides to compare the scalar with the squared norm. Squaring is safe here because both sides are nonnegative.

## The boundary

The difference between the scalar and the norm is the cone margin. A zero margin is the boundary and a negative margin is outside.

To check your understanding, square each tail entry, compare the scalar with the norm and take the norm of the tail.

The test needs no square root once both sides are squared. The margin still uses the norm itself when its size matters.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Decide membership for \(x = (3,4)\), \(y = (5,4)\) in \(Q^2\), and for \(A = \begin{pmatrix}2&1\\1&2\end{pmatrix}\), \(B = \begin{pmatrix}1&2\\2&1\end{pmatrix}\) in the PSD cone.

**Step 1.** \(Q^2 = \{(t,u) : t \ge |u|\}\). For \(x\), \(t = 3\) and \(|u| = 4\), so \(3 \ge 4\) fails: \(x \notin Q^2\).

**Step 2.** For \(y\), \(5 \ge 4\) holds, so \(y \in Q^2\). Its boundary distance is \(5 - 4 = 1\).

**Step 3.** For \(A\), attempt a Cholesky factorisation: \(A = LL^\top\) needs \(L_{11} = \sqrt2\), \(L_{21} = 1/\sqrt2\), then \(L_{22}^2 = 2 - 1/2 = 3/2 > 0\). The factorisation succeeds, so \(A \succ 0\).

**Step 4.** For \(B\), the same attempt needs \(L_{22}^2 = 1 - 4 = -3\), which is negative, so the factorisation fails and \(B\) is not positive semidefinite. Its eigenvalues are \(3\) and \(-1\).

**Answer.** \((3,4) \notin Q^2\), \((5,4) \in Q^2\), \(A \succ 0\), \(B \not\succeq 0\).

**Check.** For \(B\), the vector \((1,-1)\) gives \((1,-1)B(1,-1)^\top = 1 - 2 - 2 + 1 = -2 < 0\), a direct violation.

## Derivation

Membership in \(Q^n\) is decided by one comparison, \(t \ge \|u\|_2\), costing \(O(n)\) arithmetic. Membership in the PSD cone is decided by a symmetric factorisation: the Cholesky algorithm succeeds with positive pivots exactly when the matrix is positive definite, and a zero pivot with a consistent remainder indicates semidefiniteness. A cheaper necessary condition is that every diagonal entry be non-negative, since \(e_i^\top A e_i = A_{ii}\); a \(2 \times 2\) block with a negative determinant already certifies non-membership. Deciding membership is a feasibility question, not an optimisation, which is why no dual certificate is needed.

### Common mistake

Testing only the diagonal entries and concluding membership. \(\begin{pmatrix}1&2\\2&1\end{pmatrix}\) has positive diagonal and is indefinite; the off-diagonal entry breaks it.
