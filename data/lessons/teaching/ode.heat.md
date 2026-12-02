# Heat Equation and Separation of Variables

**Heat equation:** $u_t = k u_{xx}$ on a rod $[0, L]$. **Separation:** assume $u = X(x)T(t)$; then $X''/X = T'/(kT) = -\lambda$, one ODE per factor.

## Worked: splitting into two ODEs

Insert $u = X(x)T(t)$ into $u_t = k u_{xx}$:
1. Get $X T' = k X'' T$, then divide by $kXT$: $T'/(kT) = X''/X$.
2. Left side depends only on $t$, right only on $x$, both equal one constant $-\lambda$.
3. So $T' = -k\lambda T$ gives $T = C e^{-k\lambda t}$, and $X'' + \lambda X = 0$ carries the spatial shape.

So separation trades one PDE for a decay ODE in time and an oscillation ODE in space.

## Worked: modes on a unit rod

Take $L = \pi$ with ends pinned at zero:
1. $X'' + \lambda X = 0$ with $X(0) = X(\pi) = 0$ forces $\lambda_n = n^2$ and $X_n = \sin(nx)$.
2. Each mode decays as $e^{-k n^2 t}$: higher $n$ dies faster.
3. Initial $u(x, 0) = \sin x$ is already mode one, so $u(x, t) = e^{-kt} \sin x$.

So a pure sine just fades in place, and general data is a sum of such fading modes.

## Smoothing and the maximum principle

Heat peaks cannot sit inside the rod: the maximum over space-time lives on the boundary (initial data or rod ends). Even jagged initial data is instantly smooth for $t > 0$, diffusion irons every corner.

## Theorem (decay of heat modes)

For $u_t=ku_{xx}$ on $(0,L)$ with Dirichlet boundary conditions, the solution with data $u_0$ is
$$u(t,x)=\sum_{n\ge1}b_n e^{-k(n\pi/L)^2t}\sin\frac{n\pi x}{L},$$
where $b_n$ are the sine coefficients of $u_0$, so every mode decays at its own exponential rate.

## Proof

Separating $u=T(t)X(x)$ gives $T'/(kT)=X''/X=-\lambda$; with the boundary conditions $\lambda=(n\pi/L)^2$ and $X=\sin(n\pi x/L)$. Each mode solves its own first-order equation, and the series converges uniformly for $t>0$ because the exponential factors dominate the bounded coefficients, so term-by-term differentiation is legitimate.

## Worked example

Solve $u_t=u_{xx}$ on $(0,\pi)$, zero at both ends, with $u(0,x)=\sin2x$.

**Step 1.** The data are already a single eigenfunction, with $n=2$ and $b_2=1$.

**Step 2.** The decay rate is $k(n\pi/L)^2=1\cdot4=4$.

**Step 3.** Hence $u=e^{-4t}\sin2x$.

**Answer.** $u(t,x)=e^{-4t}\sin2x$, decaying with time constant $\frac14$.

**Check.** $u_t=-4e^{-4t}\sin2x$ and $u_{xx}=-4e^{-4t}\sin2x$ agree; the boundary values vanish for all $t$.

### Common mistake

Using $n\pi/L$ rather than its square as the decay rate, which makes the higher modes decay too slowly.
