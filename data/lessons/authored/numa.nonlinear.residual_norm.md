# Residual norms

The residual measures how far the current iterate is from satisfying the equation. Its norm gives a computable stopping test, though it bounds the error only through the conditioning.

## Definition

For \(F(x)=0\) the residual is \(F(x)\); for \(Ax=b\) it is \(b-Ax\). The Euclidean norm is the square root of the sum of squares.

## Relative test

Dividing by the norm of the right-hand side gives a scale-free measure. A tolerance of \(10^{-8}\) asks for eight significant digits in the residual.

## Relation to error

The error is bounded by the inverse Jacobian times the residual. An ill-conditioned problem can have a small residual and a large error.

To check your understanding, form the residual, divide by the right-hand side and relate residual to error.

A small residual is evidence of convergence, not proof of accuracy.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (stopping tests measure different things)

The residual $\|F(x_k)\|$ measures how well the equation is satisfied, the step $\|x_{k+1}-x_k\|$ measures how far the iteration moved, and the error $\|x_k-x^*\|$ is what matters but is unknown; they are related by $\|x_k-x^*\|\approx\|J^{-1}F(x_k)\|\le\|J^{-1}\|\|F(x_k)\|$.

## Proof

Linearising about the root gives $F(x_k)\approx J(x^*)(x_k-x^*)$, so the error is the residual mapped through $J^{-1}$ and the bound follows. A small residual with an ill-conditioned Jacobian therefore does not imply a small error, and a small step can occur far from the root if the iteration is stagnating.

## Worked example

**Step 1.** $F(x)=x^2-2$ at $x=1.414$: residual $|1.414^2-2|=0.0039$.
**Step 2.** The true error is $1.41421-1.414=0.00021$, and $J^{-1}=1/(2x)=0.354$.
**Step 3.** $0.354\cdot0.0039=0.00138$, an upper bound on the error.

**Answer.** residual $3.9\times10^{-3}$ but error $2.1\times10^{-4}$.

**Check.** The product $\|J^{-1}\|\|F\|=1.4\times10^{-3}$ bounds the error, and the actual error sits below it.

### Common mistake

stopping when the residual is small in a problem with a singular Jacobian; the error can then be arbitrarily large.
