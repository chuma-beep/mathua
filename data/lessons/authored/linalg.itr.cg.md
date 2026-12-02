# Conjugate gradients

Conjugate gradients solves a symmetric positive definite system by minimising the quadratic form along mutually conjugate directions. It needs one matrix-vector product per step.

## Directions

Search directions are chosen to be conjugate with respect to the matrix. Each step is optimal along its direction and never spoils earlier directions.

## Short recurrence

The method needs only the current residual and direction, not the whole Krylov basis. This keeps storage constant.

## Finite termination

In exact arithmetic the method reaches the solution in at most n steps. Rounding usually delays termination, so a residual tolerance is used.

To check your understanding, choose conjugate directions, update the residual and bound by n steps.

Conjugate gradients is the Krylov method that fits in a fixed amount of memory.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (conjugate gradients minimises the $A$-norm)

For SPD $A$, the conjugate-gradient iterate $x_k\in x_0+K_k(A,b-Ax_0)$ minimises the $A$-norm of the error $\|e\|_A=\sqrt{e^{\mathsf T}Ae}$ over that Krylov subspace, and terminates in at most $n$ steps in exact arithmetic.

## Proof

With $p_0,\dots,p_{k-1}$ $A$-orthogonal and spanning $K_k$, the minimiser of $\|e\|_A^2$ over $x_0+\mathrm{span}\{p_i\}$ has coefficients $p_i^{\mathsf T}r_0/p_i^{\mathsf T}Ap_i$, which is exactly the CG update. The residual recurrence keeps $r_k\perp K_k$ and the $A$-orthogonality keeps the search directions independent until the residual vanishes, which happens within $n$ steps because $K_n=\mathbb R^n$.

## Worked example

$A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, $x_0=0$.

**Step 1.** $p_0=b=(1,2)$, $\alpha_0=\frac{b^{\mathsf T}b}{b^{\mathsf T}Ab}=\frac{5}{11}=0.4545$, so $x_1=(0.4545,0.9091)$.

**Step 2.** The residual $r_1=b-Ax_1=(-0.4545,-0.3636)$ is $A$-orthogonal to $p_0$, so one more step lands on the exact solution.

**Answer.** $x_2=(0.0909,\,0.6364)$, reached in two steps for $n=2$.

**Check.** $Ax=(0.3636+0.6364,\,0.0909+1.9091)=(1,2)$.

### Common mistake

Using CG on a symmetric indefinite or non-symmetric system, where the $A$-norm is not an inner product and the theory collapses.
