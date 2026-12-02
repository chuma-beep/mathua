# The implicit heat scheme

The implicit heat scheme evaluates the spatial operator at the new time level. It is unconditionally stable, at the price of solving a linear system at every step.

## The system

The update is \((I-rL)u^{n+1}=u^{n}\), where \(L\) is the second-difference matrix. In one dimension the matrix is tridiagonal and the Thomas algorithm costs \(O(n)\).

## Stability

The amplification factor is \(1/(1+4r\sin^{2}(\theta/2))\), whose magnitude never exceeds one. Any positive step is stable.

## Accuracy

The scheme is first order in time and second order in space, and large steps smear sharp features. Stability does not imply accuracy.

To check your understanding, form the implicit matrix, write the amplification factor and state the order in time.

Implicit diffusion removes the step limit and adds a linear solve.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (backward Euler for the heat equation is unconditionally stable)

The scheme
$$U_i^{n+1}-r\bigl(U_{i+1}^{n+1}-2U_i^{n+1}+U_{i-1}^{n+1}\bigr)=U_i^n$$
is first order in time, second in space, and stable for every $r>0$; each step solves a tridiagonal system.

## Proof

The Fourier amplification factor is $g=1/(1+4r\sin^2(\theta/2))$, whose modulus is at most 1 for all $r>0$ and all $\theta$, so no restriction on $k$ arises. The price is that the unknowns at the new time level are coupled, giving the tridiagonal system, which the Thomas algorithm solves in $O(n)$ work. Consistency to $O(k+h^2)$ follows from expanding about $t_{n+1}$.

## Worked example

**Step 1.** $h=0.1$, $k=0.05$, so $r=5$, far beyond the explicit limit $0.5$.
**Step 2.** With two interior points the system is $(1+2r)U_i-rU_{i\pm1}=\text{old}$.
**Step 3.** The amplitude factor is $1/(1+4\cdot5\cdot0.02447)=1/1.4894=0.6714$, stable.

**Answer.** $r=5$ is stable, and reaches $T=1$ in 20 steps instead of 1000.

**Check.** The exact factor is $e^{-5\cdot0.009789}=0.9523$, so the step is stable but inaccurate: stability is not accuracy.

### Common mistake

using backward Euler with a huge step and trusting the answer; unconditional stability allows large $k$ but the $O(k)$ error then dominates.
