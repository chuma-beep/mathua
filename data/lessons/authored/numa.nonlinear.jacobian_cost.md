# Jacobian assembly

Assembling a Jacobian can dominate the cost of a Newton step. Finite differences need one perturbation per unknown, while automatic differentiation pays a constant factor.

## Finite differences

A forward difference needs \(n+1\) evaluations for n unknowns, or \(2n\) for a central difference. The accuracy is \(O(h)\) or \(O(h^{2})\).

## Automatic differentiation

Forward mode propagates one direction per pass, so a full Jacobian costs n passes. Reverse mode gives one row per pass, which suits many residuals and few unknowns.

## Structure

A sparse Jacobian needs far fewer perturbations when columns share a sparsity pattern. Graph colouring groups compatible columns.

To check your understanding, count forward evaluations, use forward mode and colour the columns.

The cheapest Jacobian is the one that exploits the structure of the residual.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Jacobian is the dominant cost)

Each Newton step needs $n^2$ partial derivatives and an $O(n^3)$ solve; with finite-difference derivatives the cost is $n+1$ function evaluations per column, so one step costs $O(n)$ function evaluations plus $O(n^3)$ arithmetic.

## Proof

Column $j$ of the Jacobian is approximated by $(F(x+he_j)-F(x))/h$, one extra evaluation per column, so $n$ columns cost $n$ evaluations. The linear solve is a factorisation costing $\frac23n^3$ flops. Unless derivatives are available analytically, the function evaluations dominate whenever $F$ is expensive.

## Worked example

**Step 1.** $n=100$ and each $F$ evaluation costs 1 ms.
**Step 2.** Finite-difference Jacobian: 100 evaluations, 0.1 s per step.
**Step 3.** The $O(n^3)$ solve is about $6.7\times10^{5}$ flops, microseconds.

**Answer.** about $0.1$ s per step, dominated entirely by the Jacobian.

**Check.** A 10-step solve costs 1 s, of which the linear algebra accounts for well under $1\%$.

### Common mistake

recomputing the Jacobian at every step for a mildly nonlinear problem; a modified Newton with a frozen Jacobian often converges in comparable time at a fraction of the cost.
