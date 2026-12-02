# The Crank-Nicolson scheme

Crank-Nicolson averages the explicit and implicit operators at the two time levels. It is second order in time and unconditionally stable, which makes it a default for diffusion.

## The average

The scheme uses \(\theta=1/2\), so each side carries half the spatial operator. The update solves \((I-\tfrac{r}{2}L)u^{n+1}=(I+\tfrac{r}{2}L)u^{n}\).

## Order

The time truncation error cancels to second order. The price is a linear system at every step.

## Behaviour

Very large steps produce oscillatory transients near sharp initial data even though the scheme is stable. A few fully implicit steps at the start damp them.

To check your understanding, split the operator in half, cancel the first-order term and recognise the oscillation.

Crank-Nicolson is the midpoint rule applied to a stiff spatial operator.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Crank-Nicolson is second order and unconditionally stable)

Averaging explicit and implicit at the half step,
$$\frac{U^{n+1}-U^n}{k}=\frac12\bigl(LU^{n+1}+LU^n\bigr),$$
gives a scheme of order $O(k^2+h^2)$ and amplitude factor $g=\frac{1-2r\sin^2(\theta/2)}{1+2r\sin^2(\theta/2)}$, so it is stable for all $r>0$ but not $L$-stable: $g\to-1$ as $r\to\infty$.

## Proof

Expanding about $t_{n+1/2}$ makes the two half-step evaluations combine into the second-order central difference in time, cancelling the $O(k^2)$ term that backward Euler leaves. The amplification follows by applying the two operators to a Fourier mode. In the stiff limit the numerator and denominator both tend to $-2r\sin^2$ and $2r\sin^2$, so $g\to-1$: the fast mode is not damped, which is the $L$-stability failure.

## Worked example

**Step 1.** Same $h=0.1$, $k=0.001$: the discrete eigenvalue is $9.789$.
**Step 2.** $g=(1-0.004894)/(1+0.004894)=0.99026$.
**Step 3.** Exact $e^{-0.009789}=0.99026$, explicit $0.99021$, backward Euler $0.99031$.

**Answer.** $g=0.99026$, matching the exact factor to five digits.

**Check.** Crank-Nicolson is the closest of the three to the exact decay at this step, as its second-order accuracy predicts.

### Common mistake

using Crank-Nicolson on a stiff problem with a rough initial condition; the $g	o-1$ behaviour produces oscillations that do not decay.
