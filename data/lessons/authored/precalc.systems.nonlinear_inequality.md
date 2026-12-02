# Nonlinear inequalities in two variables

A nonlinear inequality describes a region rather than a curve. The boundary curve and a test point determine the region.

## The boundary

Replace the inequality by an equation to draw the boundary. A strict inequality uses a dashed boundary. A non-strict inequality uses a solid boundary.

## Test points

Choose a point not on the boundary and substitute it into the inequality. A true result means the region contains that point. The other side of the boundary is the complement.

## Solid and dashed boundaries

The boundary itself belongs to the solution only when equality is allowed. A circle and a parabola can create several regions. Test each region separately.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (testing a region)

For a system of inequalities in two variables, the solution set is the intersection of the individual regions, and each region is decided by testing one point: if the test point satisfies the strict inequality, its whole connected component does.

## Proof

Each inequality $f(x,y)\le c$ with $f$ continuous has a closed region as its solution set, and the boundary is the level curve $f=c$. On a connected component of the complement of the boundary the sign of $f-c$ cannot change without crossing zero, so one test point decides the component. The solution set of the system is the intersection of the closed regions, which is closed.

## Worked example

Describe the region $y\ge x^2$ and $y\le4$.

**Step 1.** $y\ge x^2$ is the inside of the parabola, opening upward with vertex at the origin.

**Step 2.** $y\le4$ is the half-plane below the horizontal line.

**Step 3.** The intersection is the parabolic cap between the parabola and $y=4$, with $x$ ranging over $[-2,2]$ where $x^2\le4$.

**Step 4.** Test: $(0,1)$ satisfies $1\ge0$ and $1\le4$; $(0,5)$ fails the second; $(3,1)$ fails the first.

**Answer.** The cap $\{(x,y): x^2\le y\le4\}$, a closed region.

**Check.** The corner points $(\pm2,4)$ satisfy both with equality, so they lie on the boundary, as a closed region requires.

### Common mistake

Testing a point on the boundary curve, where the inequality is an equality and the test decides nothing. Choose an interior point.
