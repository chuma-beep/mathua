# The dual linear program

Every linear program has a dual, built from the same data with the roles of objective and right-hand side exchanged. The dual has one variable per primal constraint and one constraint per primal variable. Weak duality says every dual-feasible value bounds every primal-feasible value, which is the source of certificates of optimality.

## Writing the dual

For a primal with a minimizing objective, equality constraints and non-negative variables, the dual maximizes the product of the right-hand side with the dual variables subject to the transpose of the constraint matrix times those variables being at most the objective costs. The direction of each dual constraint follows from the sign restriction of the corresponding primal variable.

## Reading a dual variable

A dual variable is associated with one primal constraint and measures the sensitivity of the optimal value to that constraint's right-hand side. Its sign and size are meaningful only at optimality or within a range. Reading it correctly requires knowing the primal form and the sign conventions.

## Comparing dimensions

The primal has as many constraints as the dual has variables, and as many variables as the dual has constraints. The constraint matrix of the dual is the transpose of the primal matrix. Checking those counts after a conversion catches the most common transcription error.

The dual is not a second problem to solve from scratch. It is a certificate, a sensitivity report and a bound, all encoded in the same matrix.

## Worked example

Form the dual of "minimise \(2x_1+3x_2\) subject to \(x_1+x_2\ge 4\), \(x_1+3x_2\ge 6\), \(x\ge 0\)".

**Step 1. One dual variable per constraint.** The constraints are "at least", so \(y_1,y_2\ge 0\).

**Step 2. Transpose the data.** The primal cost becomes the dual right side and the primal right side becomes the dual cost: maximise \(4y_1+6y_2\).

**Step 3. One dual constraint per primal variable.** \(y_1+y_2\le 2\) and \(y_1+3y_2\le 3\).

**Step 4. Solve both.** The primal optimum is at \((3,1)\) with value \(9\). The dual optimum is at \((1.5,0.5)\) with value \(4(1.5)+6(0.5)=9\).

**Answer.** The two values agree, as the duality theorem predicts.

**Check.** Both primal constraints are tight at \((3,1)\), and both dual constraints are tight at \((1.5,0.5)\), which is complementary slackness in action.

## Derivation

Multiply each primal constraint by its multiplier and sum: \(y_1(x_1+x_2)+y_2(x_1+3x_2)\ge 4y_1+6y_2\). With \(y\ge0\) the left side is at most \((2,3)^\top x\) whenever the coefficient bounds hold, so \(4y_1+6y_2\) is a lower bound on every feasible primal value.

### Common mistake

Reversing the inequality direction. A "minimise" primal with "at least" constraints gives "maximise" dual with "at most" constraints; flipping either one breaks the bound.
