# Orthogonal projection

The orthogonal projection returns the closest point of a set to a given point. For a convex set it is unique and nonexpansive.

## The definition

The projection minimises the distance to the input over the set. The residual is orthogonal to every feasible direction at the projection.

## A convex set

For a convex set the projection is unique. A nonconvex set can have several nearest points and the projection may jump as the input moves.

## Nonexpansiveness

Projections onto convex sets never increase distances between points. That property is what makes projected methods stable.

To check your understanding, project a point, project onto a convex set and compare two projections.

Projection is how a constrained step becomes feasible without a constrained solve.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Project \((1,2)\) onto the line \(x+y=4\).

**Step 1. Check the point.** \(1+2=3\ne4\), so the point is outside.

**Step 2. Project along the normal.** The normal is \((1,1)\), and the signed distance is \((3-4)/\sqrt2=-1/\sqrt2\).

**Step 3. Move to the line.** The projection is \((1,2)-\tfrac{3-4}{2}(1,1)=(1.5,2.5)\).

**Answer.** The projection is \((1.5,2.5)\), at distance \(1/\sqrt2\approx0.71\).

**Check.** The projected point satisfies \(1.5+2.5=4\), and the difference \((0.5,-0.5)\) is parallel to the normal, as orthogonality requires.

## Theorem

The projection onto a closed convex set exists and is unique, and a point \(p\in C\) is the projection of \(v\) exactly when \((v-p)^\top(y-p)\le0\) for every \(y\in C\). For a linear subspace the condition becomes orthogonality to the subspace.

### Common mistake

Projecting onto the wrong side of an inequality. For \(x+y\le4\) a point already inside needs no projection, and projecting it anyway moves it for no reason.
