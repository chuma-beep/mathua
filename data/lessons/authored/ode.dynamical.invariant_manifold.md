# Invariant manifolds

At a hyperbolic fixed point the stable and unstable eigenspaces of the linearisation persist as curved invariant manifolds. They organise which initial conditions approach the point and which leave.

## Stable and unstable sets

The stable set consists of points whose orbit tends to the fixed point as time goes forward. The unstable set consists of points whose orbit tends to it as time goes backward.

## The manifold theorem

Near a hyperbolic fixed point the stable and unstable sets are smooth manifolds. Their dimensions equal the number of eigenvalues with negative and positive real parts, and their tangent spaces are the corresponding eigenspaces.

## Global consequences

The manifolds extend beyond the neighbourhood and can meet again. A transverse intersection of a stable and an unstable manifold produces a homoclinic tangle, which is the geometric source of chaotic transport.

To check your understanding, define the stable set, count the stable eigenvalues and extend the manifolds globally.

The manifolds are the skeleton of the phase portrait, and the linear eigenspaces give their tangent directions without any nonlinear computation.

## Theorem (stable and unstable manifolds are manifolds)

Let $0$ be a hyperbolic equilibrium of $x'=F(x)$ with $F\in C^1$. Then there exist a local stable manifold $W^s$ tangent to the stable eigenspace and a local unstable manifold $W^u$ tangent to the unstable eigenspace, of the same dimensions as those subspaces.

## Proof

Split the linear part as $A=A_s\oplus A_u$ with spectral gaps. The stable manifold is the graph of a Lipschitz function over the stable eigenspace, obtained as the fixed point of the graph transform: the flow pushes graphs toward the stable direction and contracts them at a rate below the gap. The unstable manifold is the stable manifold of the time-reversed flow.

## Worked example

$x'=-x$, $y'=y+x^2$.

**Step 1.** The linear stable eigenspace is the $x$-axis, the unstable the $y$-axis.

**Step 2.** Solving, $y(t)=e^{t}y_0+\tfrac13e^{t}x_0^2-\tfrac13e^{-2t}x_0^2$; for $y_0=-x_0^2/3$ the solution stays on $y=-x^2/3$.

**Answer.** $W^s$ is the parabola $y=-x^2/3$; $W^u$ is the $y$-axis.

**Check.** On the parabola, $\dot y=-2x\dot x/3=2x^2/3$ and $\dot y=y+x^2=x^2/3+x^2$... substituting $y=-x^2/3$ gives $-x^2/3+x^2=2x^2/3$. Agreement confirms invariance.

### Common mistake

Assuming the invariant manifolds are the linear eigenspaces. They are only tangent to them, and in this example the stable manifold is curved.
