# The isoperimetric problem

An isoperimetric problem extremises one functional subject to a constraint on another. A Lagrange multiplier turns it into an unconstrained Euler-Lagrange problem for the combined integrand.

## The constrained problem

The admissible curves must satisfy a second integral condition in addition to the boundary values. The constraint defines a subset of curves, and the extremum is sought inside that subset.

## The multiplier

Subtracting a multiple of the constraint integrand from the objective produces a new Lagrangian. Stationarity of the new functional for every admissible variation is the Euler-Lagrange equation of the combination.

## The classical example

Maximising area at fixed perimeter gives a circle. The Euler-Lagrange equation of the combined integrand has constant curvature as its solution, and the multiplier is fixed by the perimeter.

To check your understanding, write the objective, form the combined integrand and set up area and perimeter.

The multiplier is the same device as in constrained optimisation, and the variational version produces a differential equation rather than an algebraic system.

## Theorem (constrained extrema and the isoperimetric inequality)

If $y$ extremises $J[y]=\int L\,dx$ subject to $K[y]=\int M\,dx=\text{const}$ and $K$ is not stationary at $y$, then there is a constant $\lambda$ with $y$ stationary for $J-\lambda K$; in particular among closed curves of fixed perimeter $P$ the circle encloses the largest area, $A\le P^2/(4\pi)$.

## Proof

For a critical point of $J$ restricted to the level set $\{K=c\}$, the derivative $DJ$ must vanish on the kernel of $DK$; otherwise a small adjustment inside the level set would change $J$. Hence $DJ=\lambda DK$ for some scalar $\lambda$, which is exactly stationarity of $J-\lambda K$, and the Euler–Lagrange equation for $L-\lambda M$ follows. Applying this to $A-\lambda P$ in arclength parametrisation gives constant curvature $1/\lambda$, whose closed solutions are circles; evaluating both functionals on the circle gives equality in $A\le P^2/(4\pi)$.

## Worked example

Fix $P=2\pi$.

**Step 1.** The circle of perimeter $2\pi$ has radius 1 and area $\pi=3.1416$.

**Step 2.** The square of perimeter $2\pi$ has side $\pi/2$ and area $(\pi/2)^2=2.4674$.

**Step 3.** The bound $P^2/(4\pi)=4\pi^2/(4\pi)=\pi$ is attained only by the circle.

**Answer.** The circle wins by $0.67$ square units over the square of the same perimeter.

**Check.** $A/P^2=1/(4\pi)=0.0796$ for the circle, and $2.4674/(4\pi^2)=0.0625$ for the square, both below the bound.

### Common mistake

Extremising $J$ and $K$ separately, or dropping $\lambda$ after forming $J-\lambda K$. The multiplier carries the constraint through the Euler–Lagrange equation.
