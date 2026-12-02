# Nullclines

A nullcline is where one component of the vector field vanishes. The intersections of nullclines are the fixed points, and the signs between them give the direction of the flow.

## Definition

The horizontal nullcline is the set where the horizontal velocity is zero, so the flow is vertical there. The vertical nullcline is the set where the vertical velocity is zero, so the flow is horizontal there.

## Reading the signs

Each nullcline divides the plane into regions of fixed sign for one component. Testing one point in each region determines the direction of every arrow without solving the system.

## Fixed points and crossings

A fixed point lies where both components vanish, which is an intersection of the two nullclines. A tangential intersection is degenerate, and the linearisation there may have a zero eigenvalue.

To check your understanding, set one component to zero, pick a test point in a region and intersect the two nullclines.

Nullclines are the cheapest phase-portrait tool because they need only the algebraic signs of the two components.

## Theorem (the phase portrait is organised by the nullclines)

For $x'=f(x,y)$, $y'=g(x,y)$, the $x$-nullcline $f=0$ carries vertical tangents and the $y$-nullcline $g=0$ horizontal tangents; their intersections are equilibria, and the sign of $fg$ in each region fixes the quadrant of the vector field there.

## Proof

Where $f=0$ the velocity is $(0,g)$, vertical (or zero); where $g=0$ it is $(f,0)$, horizontal. Intersections satisfy both, hence equilibria. On a connected region between nullclines neither $f$ nor $g$ changes sign, so the direction quadrant is constant throughout it.

## Worked example

$x'=x(1-y)$, $y'=y(x-1)$.

**Step 1.** Nullclines: $x=0$, $y=1$ for $x'$; $y=0$, $x=1$ for $y'$.

**Step 2.** Equilibria $(0,0)$ and $(1,1)$; the lines divide the plane into four quadrants around $(1,1)$.

**Step 3.** At $(0.5,0.5)$: $x'=0.25>0$, $y'=-0.25<0$, so orbits move down-right there.

**Answer.** A centre-like circulation around $(1,1)$ with a saddle at the origin.

**Check.** The linearisation at $(1,1)$ gives $\begin{pmatrix}0&-1\\1&0\end{pmatrix}$, purely imaginary, consistent with closed orbits.

### Common mistake

Reading nullclines as trajectories. They are not solution curves; they are where one component of the velocity vanishes, and orbits cross them with vertical or horizontal tangents.
