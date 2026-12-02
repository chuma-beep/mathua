# Gradient flows

A gradient flow moves against the gradient of a potential, so the potential decreases along every trajectory. The dynamics cannot oscillate and every bounded orbit converges to a critical point.

## The equation

The velocity is minus the gradient of the potential. Stationary points of the flow are exactly the critical points of the potential, so the fixed points are read from an algebraic equation.

## Monotone decrease

The time derivative of the potential along the flow is minus the squared gradient. It is negative wherever the gradient is non-zero, so the potential is a Lyapunov function with no oscillation possible.

## Convergence

LaSalle's invariance principle says a bounded orbit converges to the largest invariant set inside the zero set of the derivative. For a gradient flow that set is the critical points, and the local curvature sets the rate.

To check your understanding, write the gradient flow, differentiate the potential and apply LaSalle's principle.

A gradient flow is the simplest dynamical system with a Lyapunov function, and it is the continuous limit of gradient descent.

## Theorem (gradient flows have no closed orbits)

For $x'=-\nabla V(x)$ with $V\in C^2$, $V$ decreases strictly along non-constant orbits, so no non-constant periodic orbit exists and every bounded orbit converges to a critical point.

## Proof

$\frac{d}{dt}V(x(t))=-|\nabla V(x(t))|^2\le0$, with equality only where $\nabla V=0$. Along a closed orbit $V$ would return to its initial value after decreasing, which is impossible unless the orbit is a point. Since $V$ is bounded below on a compact invariant set and decreasing, it converges, and its limit must be critical.

## Worked example

$V(x,y)=\tfrac12(x^2+4y^2)$, so $x'=-x$, $y'=-4y$.

**Step 1.** $\dot V=-(x^2+16y^2)\le0$.

**Step 2.** Solutions are $x=x_0e^{-t}$, $y=y_0e^{-4t}$, decaying to the origin.

**Answer.** The origin is globally asymptotically stable; there is no cycle.

**Check.** $\dot V=-x_0^2e^{-2t}-16y_0^2e^{-8t}<0$ for any nonzero data.

### Common mistake

Expecting a gradient flow to be unable to spiral; it can curve, but it cannot return. A system with a limit cycle must have a non-gradient term, such as the rotation in the van der Pol equation.
