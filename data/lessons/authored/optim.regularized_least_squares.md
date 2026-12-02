# Regularised least squares

A regulariser adds a penalty on the coefficients to a least-squares objective. The penalty trades fit against size.

## The penalty

A quadratic penalty adds a positive multiple of the squared norm of the coefficients. The objective stays smooth and the solution is a linear system with a shifted diagonal.

## The effect

The penalty shrinks the coefficients toward zero. A larger penalty gives a smaller norm and a larger residual on the training data.

## Choosing the penalty

The penalty is chosen by cross-validation or by a validation split. Too small overfits and too large underfits.

To check your understanding, write the penalised objective, compare two penalties and try a grid.

A regulariser is a prior written as a penalty, and the penalty strength is the decision.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Repeat the fit of \(y=ax\) to \((1,2)\) and \((2,3)\) with a ridge penalty \(\lambda=1\).

**Step 1. Objective.** \(S(a)=(2-a)^2+(3-2a)^2+a^2\).

**Step 2. Differentiate.** \(S'(a)=10a-16+2a=12a-16\).

**Step 3. Solve.** \(a=4/3\approx1.333\), smaller than the unpenalised \(1.6\).

**Answer.** The penalty shrinks the slope towards zero, and the amount depends on the data scale.

**Check.** As \(\lambda\to\infty\) the slope tends to \(0\), and as \(\lambda\to0\) it returns to \(1.6\).

## Derivation

Adding \(\lambda\|x\|^2\) to the squared residual gives \((A^\top A+\lambda I)x=A^\top b\). The shift is exactly what makes the system positive definite, so a rank-deficient design becomes solvable and the solution is unique.

### Common mistake

Comparing penalties across differently scaled features. The penalty is not scale invariant, and standardising the columns is what makes one \(\lambda\) comparable to another.
