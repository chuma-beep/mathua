# The Hartman-Grobman theorem

The Hartman-Grobman theorem says a hyperbolic fixed point and its linearisation have the same phase portrait up to a homeomorphism. The nonlinear terms bend the picture but do not change its topology.

## Hyperbolicity

The theorem needs every eigenvalue of the Jacobian to have a non-zero real part. That condition rules out a centre, where the linear and nonlinear portraits can genuinely differ.

## Topological conjugacy

A homeomorphism defined near the fixed point carries trajectories of the nonlinear flow onto trajectories of the linear flow. It preserves order in time and the topology of the orbits, not their shape.

## What is not preserved

Angles between orbits, distances and periods are not preserved. A linear centre can become a nonlinear spiral with a very different rate, which is why a zero real part needs a separate analysis.

To check your understanding, compute the eigenvalues, state the conjugacy and compare a centre with a spiral.

The theorem is the licence to classify a nonlinear fixed point by its Jacobian, and the licence expires exactly at the imaginary axis.

## Theorem (Hartman–Grobman)

If $A=DF(0)$ has no eigenvalue on the imaginary axis, then near the equilibrium the nonlinear flow is topologically conjugate to the flow of $x'=Ax$: a homeomorphism carrying orbits to orbits and preserving the direction of time.

## Proof

One constructs the conjugacy by matching the stable and unstable foliations of the nonlinear system with those of the linear one. On the stable manifold the nonlinear flow is a contraction with a rate separated from 1 by the spectral gap; the same holds for the inverse on the unstable manifold. A fixed-point argument then produces a homeomorphism intertwining the two flows.

## Worked example

For $x'=-x+x^3$, $y'=y$, $A=\mathrm{diag}(-1,1)$ is hyperbolic.

**Step 1.** The linear system is a saddle with axes as invariant manifolds.

**Step 2.** The nonlinear stable manifold is $y=0$ with $x(t)=x_0e^{-t}(1-x_0^2+x_0^2e^{-2t})^{-1/2}$, which approaches 0 as $t\to\infty$ for small $x_0$.

**Answer.** A saddle topologically conjugate to the linear one.

**Check.** Solutions with $|x_0|<1$ stay bounded and decay; with $|x_0|>1$ they blow up in finite time, so the conjugacy is only local.

### Common mistake

Assuming differentiability of the conjugacy. Hartman–Grobman gives a homeomorphism; the map need not be smooth, and quantitative decay rates are not preserved.
