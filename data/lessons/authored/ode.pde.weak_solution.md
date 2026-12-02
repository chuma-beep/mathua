# Weak solutions

A weak solution moves the derivatives onto a smooth test function, so a solution need not have two classical derivatives. The definition extends the heat and wave equations to data that no classical solution could accept.

## Test functions

A test function is smooth and vanishes outside a compact set inside the space-time domain. Multiplying the equation by the test function and integrating leaves every term meaningful for a solution with only one derivative.

## Integration by parts

Every derivative on the solution is transferred to the test function, with a sign for each transfer. The boundary terms disappear because the test function vanishes near the boundary, which is why no boundary condition has to be imposed on the test space.

## Existence

A Galerkin approximation in finite-dimensional subspaces produces weak solutions, and the Lax-Milgram theorem gives existence and uniqueness for a coercive bilinear form. Elliptic regularity then recovers classical smoothness when the data allow it.

To check your understanding, choose a compactly supported test function, transfer each derivative and build the Galerkin subspace.

The weak formulation is the version a finite-element method actually discretises, so it is the definition with numerical consequences.

## Theorem (weak formulation transfers derivatives)

Call $u\in L^2$ a weak solution of $u_t=u_{xx}$ if for every smooth compactly supported test function $\varphi$,
$$\int_0^T\!\!\int u\,\varphi_t\,dx\,dt+\int u_0\varphi(x,0)\,dx=-\int_0^T\!\!\int u\,\varphi_{xx}\,dx\,dt .$$
Every classical solution is weak, and the weak formulation makes sense for data with no derivatives at all.

## Proof

Multiply the equation by $\varphi$, integrate over space and time, and integrate by parts once in $t$ and twice in $x$; the boundary terms vanish because $\varphi$ is compactly supported in the interior and vanishes at the spatial ends. Conversely a weak solution with enough smoothness can be integrated back by parts to recover the equation pointwise, so the formulations agree where both make sense.

## Worked example

Check that $u(t,x)=e^{-t}\sin x$ is a weak solution on $(0,\pi)$ with $u_0=\sin x$.

**Step 1.** $u_t=-e^{-t}\sin x$ and $u_{xx}=-e^{-t}\sin x$ agree, so $u$ is classical.

**Step 2.** Therefore it satisfies the weak identity for every test function by the integration-by-parts argument.

**Step 3.** Take $\varphi=\psi(t)\sin x$ with $\psi$ compactly supported in $(0,T)$: both sides reduce to $-\int\psi' e^{-t}\,dt\cdot\frac{\pi}{2}$.

**Answer.** $u$ is a weak, indeed classical, solution.

**Check.** The identity holds for $\varphi$ vanishing at $t=0$ and $t=T$, which is the class of test functions used.

### Common mistake

Requiring test functions to vanish only at the spatial boundary. They must be compactly supported in the open time interval as well, or the initial condition contributes a boundary term.
