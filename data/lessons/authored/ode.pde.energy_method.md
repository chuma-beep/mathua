# Energy methods for parabolic equations

Multiplying a parabolic equation by its own solution and integrating by parts produces an energy that cannot increase. The estimate is the standard proof that the heat equation smooths data and forgets its initial condition.

## Multiply and integrate

For u_t = u_xx, multiply by u and integrate over the domain. The product u u_t is half the time derivative of u squared, and u u_xx is a divergence minus the square of the gradient.

## Boundary terms

A Dirichlet condition makes the boundary term vanish because the solution is fixed there. A Neumann condition makes the normal derivative vanish. Either way the boundary contributes no positive term, which is what turns the identity into an inequality.

## The decay estimate

The energy decreases at a rate equal to the Dirichlet integral of the gradient. A Poincare inequality bounds that integral below by a constant times the energy, so the energy decays exponentially and the solution is unique.

To check your understanding, multiply the equation by the solution, apply the divergence theorem and apply the Poincare inequality.

The energy identity turns a partial differential equation into an inequality about one scalar, and the inequality is usually enough to prove uniqueness.

## Theorem (energy conservation and uniqueness)

For $u_{tt}=c^2u_{xx}$ on $(0,L)$ with $u(0)=u(L)=0$, the energy $E(t)=\frac12\int_0^L\bigl(u_t^2+c^2u_x^2\bigr)dx$ is constant in $t$. Consequently the initial value problem has at most one solution.

## Proof

Differentiate: $E'(t)=\int_0^L(u_tu_{tt}+c^2u_xu_{xt})dx$. Substituting $u_{tt}=c^2u_{xx}$ and integrating the second term by parts gives $E'=c^2\bigl[u_tu_x\bigr]_0^L$, and the boundary conditions make $u_t=0$ there, so $E'=0$. For uniqueness apply the same argument to the difference of two solutions, which has zero data; its energy is then zero for all time, so the difference is constant in space and vanishes on the boundary.

## Worked example

Take $c=1$, $L=1$ and $u=\sin(\pi x)\cos(\pi t)$.

**Step 1.** $u_t=-\pi\sin(\pi x)\sin(\pi t)$ and $u_x=\pi\cos(\pi x)\cos(\pi t)$.

**Step 2.** At $t=0$: $u_t=0$ and $u_x=\pi\cos\pi x$, so $E=\frac12\pi^2\int_0^1\cos^2(\pi x)dx=\frac{\pi^2}{4}$.

**Step 3.** At $t=\frac12$: $u_t=-\pi\sin\pi x$ and $u_x=0$, so $E=\frac12\pi^2\int_0^1\sin^2(\pi x)dx=\frac{\pi^2}{4}$, unchanged.

**Answer.** $E\equiv\pi^2/4$ for all $t$.

**Check.** $\int_0^1\sin^2=\int_0^1\cos^2=\frac12$, which is what makes the two computations agree.

### Common mistake

Omitting the boundary term when integrating by parts. Without $u_t(0)=u_t(L)=0$ the energy can change, and the uniqueness argument fails.
