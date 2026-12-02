# The Legendre transform

The Legendre transform replaces a function of a rate by a function of its conjugate slope. In mechanics it turns the Lagrangian into the Hamiltonian and exchanges velocities for momenta.

## Definition

The conjugate variable is the derivative of the original function. The transform is the product of the conjugate variable and the original argument minus the original function, evaluated at the argument that produces that conjugate.

## Involutivity

Applying the transform twice returns the original function when it is convex. The transform is therefore an involution on convex functions, which is why the Lagrangian and Hamiltonian pictures are equivalent rather than one being more fundamental.

## Mechanics

The momentum is the derivative of the Lagrangian with respect to velocity. The Hamiltonian is momentum times velocity minus the Lagrangian, and the velocity is eliminated in favour of the momentum.

To check your understanding, compute the conjugate variable, apply the transform again and identify the momentum.

The transform is the reason a mechanical system can be described by second-order equations in position or by first-order equations in phase space.

## Theorem (Legendre's necessary condition)

If $y$ minimises $J=\int_a^bL\,dx$ with $L\in C^2$ and $y\in C^2$, then $L_{y'y'}(x,y,y')\ge0$ on $[a,b]$; strictly positive on a minimum with no conjugate points. For a maximum the inequality reverses.

## Proof

Take the second variation with a bump $h$ supported in a small interval around $x_0$ and write $h=\varepsilon\eta$ with $\eta$ narrow. Then $\delta^2J=\int(L_{yy}h^2+2L_{yy'}hh'+L_{y'y'}h'^2)dx$, and for a highly oscillatory bump the $h'^2$ term dominates, so a minimiser must have $L_{y'y'}\ge0$ at $x_0$; otherwise a suitable oscillation lowers $J$ below its minimum value. Since $x_0$ is arbitrary the condition holds throughout.

## Worked example

**Step 1.** For $L=y'^2$ we have $L_{y'y'}=2>0$, and the stationary functions are straight lines with $J=0$, the minimum.

**Step 2.** For $L=-y'^2$, $L_{y'y'}=-2<0$, and $J=-\int y'^2$ is unbounded below: take $y=n\sin(\pi x)$ with $J=-n^2\pi^2/2\to-\infty$.

**Step 3.** For $L=y'^4$, $L_{y'y'}=12y'^2$ vanishes at $y'=0$: the condition is satisfied but degenerate, and the second variation gives no information.

**Answer.** Positive $L_{y'y'}$ certifies a minimum for the quadratic case; a negative value forbids one; a zero value is inconclusive.

**Check.** The sign of $L_{y'y'}$ matches the convexity of $L$ in the velocity, which is the same criterion for the one-dimensional problem $\min\int L$.

### Common mistake

Reading $L_{y'y'}>0$ as sufficient. It is necessary; sufficiency also needs the Jacobi condition that no conjugate point lies in the interval.
