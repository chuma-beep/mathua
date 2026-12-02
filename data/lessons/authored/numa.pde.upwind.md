# Upwind differencing

Upwind differencing takes the spatial derivative from the side the flow comes from. It keeps the scheme stable at the cost of artificial diffusion.

## The stencil

For positive speed the backward difference is used, so the stencil leans upstream. For negative speed the forward difference is used.

## Numerical diffusion

The leading truncation term is \(\tfrac{c\Delta x}{2}(1-C)u_{xx}\), a diffusion proportional to the cell size. It smears fronts even when the physical problem has none.

## Accuracy

The scheme is first order. Higher-order upwind reconstructions reduce the smearing but can produce oscillations near discontinuities.

To check your understanding, read the flow direction, identify the truncation term and state the order.

Upwind leans into the flow and pays for stability with smearing.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (upwinding adds numerical diffusion of order h)

For $u_t+au_x=0$ with $a>0$ the first-order upwind scheme is
$$U_i^{n+1}=U_i^n-C(U_i^n-U_{i-1}^n),\qquad C=\frac{ak}{h},$$
which is stable for $0\le C\le1$ and is consistent with the modified equation $u_t+au_x=\frac{ah}{2}(1-C)u_{xx}+O(h^2)$.

## Proof

Taylor expanding the backward difference and the time step gives $u_t+au_x=-\frac{ak}{2}u_{tt}-\frac{ah}{2}u_{xx}+\cdots$; eliminating $u_{tt}=a^2u_{xx}$ to leading order leaves the diffusion coefficient $\frac{ah}{2}(1-C)$. This term is positive for $C<1$, which is why the scheme is stable but smears sharp fronts.

## Worked example

**Step 1.** $a=1$, $h=0.1$, $C=0.5$, so $k=0.05$.
**Step 2.** The numerical diffusion is $ah(1-C)/2=0.1\cdot0.5/2=0.025$.
**Step 3.** Over a distance of 1 the front spreads by about $\sqrt{2\cdot0.025\cdot1}=0.2236$.

**Answer.** diffusion coefficient $0.025$, front width about $0.22$.

**Check.** At $C=1$ the coefficient vanishes and the scheme is exact for the advection equation, which the modified equation predicts.

### Common mistake

using a centred difference for the advection term because it is second order; it is unstable for any $C$, producing oscillations that grow.
