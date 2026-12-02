# Newton's method for systems

Newton's method for a system solves a linear model at each iterate and updates by its solution. The Jacobian replaces the scalar derivative.

## The step

Solve \(J(x_k)s_k=-F(x_k)\), then set \(x_{k+1}=x_k+s_k\). The Jacobian is \(n\times n\) and changes at every step.

## Local convergence

Near a simple root the error is squared at each step. Away from a root the step can be large or the Jacobian can be singular.

## Cost

Each step needs a Jacobian evaluation and a linear solve costing \(O(n^{3})\) densely. Quasi-Newton methods trade that cost for slower convergence.

To check your understanding, evaluate the Jacobian, square the error and count the Jacobian entries.

The Jacobian is the whole difficulty of Newton's method in more than one variable.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Newton for systems converges quadratically near a simple root)

For $F:\mathbb R^n\to\mathbb R^n$ with continuous Jacobian $J$ and a root $x^*$ where $J(x^*)$ is nonsingular, the iteration
$$x_{k+1}=x_k-J(x_k)^{-1}F(x_k)$$
converges quadratically from any start in a neighbourhood of $x^*$.

## Proof

Expand $F(x^*)=F(x_k)+J(x_k)(x^*-x_k)+O(\|x^*-x_k\|^2)$ and substitute the update. The linear term is exactly cancelled by the Newton step, leaving $x^*-x_{k+1}=J(x_k)^{-1}O(\|x^*-x_k\|^2)$, so the error contracts quadratically with a constant involving a bound on $J^{-1}$ and on the second derivative. Continuity of $J$ near a nonsingular point keeps the iteration inside the region where the bound applies.

## Worked example

**Step 1.** Solve $x^2+y^2=5$, $x-y=0$ from $(2,1)$.
**Step 2.** $F=(x^2+y^2-5,\,x-y)=(0,1)$ and $J=\begin{pmatrix}2x&2y\\1&-1\end{pmatrix}=\begin{pmatrix}4&2\\1&-1\end{pmatrix}$.
**Step 3.** Solve $Jp=-F=(0,-1)$: $p=(-1/3,\,2/3)$, so $x_1=(1.6667,\,1.6667)$.

**Answer.** one step gives $(1.6667,\,1.6667)$, converging to $(1.5811,\,1.5811)$.

**Check.** $x=y=\sqrt{2.5}=1.58114$ satisfies $2(2.5)=5$ and $x-y=0$.

### Common mistake

forming the Jacobian but forgetting the minus sign, which moves away from the root and diverges.
