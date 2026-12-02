# Preconditioning

A preconditioner multiplies the system by an approximate inverse. A good one reduces the condition number and with it the iteration count.

## The idea

Solving a transformed system with the same solution can be easier. The preconditioner should be cheap to apply and close to the inverse of the matrix.

## Condition number

The iteration count of a first-order or Krylov method grows with the condition number. A preconditioner that lowers it lowers the count.

## Cost

Each iteration pays for one preconditioner application. A strong preconditioner that is expensive can lose to a weak cheap one.

To check your understanding, apply a preconditioner, compute a condition number and cost an application.

Preconditioning is the art of changing the problem without changing its answer.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Precondition \(A=\mathrm{diag}(1,100)\) to reduce the condition number.

**Step 1. Condition number.** \(\kappa=100\).

**Step 2. Choose \(M^{-1}=\mathrm{diag}(1,1/100)\).** Then \(M^{-1}A=I\), with condition number \(1\).

**Step 3. Interpret.** Gradient descent on the preconditioned system converges in one step, while on the original it needs about \(100\) iterations for a fixed accuracy.

**Answer.** A diagonal preconditioner removes the scale difference exactly.

**Check.** A preconditioner of \(\mathrm{diag}(1,1/10)\) would leave \(\kappa=10\), better than the original and worse than exact scaling.

## Theorem

Preconditioning replaces the system \(Ax=b\) by \(M^{-1}Ax=M^{-1}b\), and the convergence rate depends on the condition number of \(M^{-1}A\). A good \(M\) approximates \(A\) well enough to cluster the spectrum, and is cheap enough that applying \(M^{-1}\) costs little.

### Common mistake

Choosing a preconditioner that is accurate but expensive. The total cost is iterations times the preconditioner's cost, and an exact inverse is never worth it.
