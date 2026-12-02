# Intersections of polar curves

Two polar curves can meet at a point even when their equations do not give the same radius at the same angle. Intersection questions need both algebra and geometry.

## Solving polar equations

Set the two radius expressions equal and solve for theta. Each solution gives a common point. Check the point in both equations.

## Angles and common points

Polar coordinates are not unique. The same point can be written with a negative radius and an angle shifted by pi. This is why algebra can miss an intersection.

## Counting intersections

Plot or sample the curves to catch coincident points. A circle and a line through the pole can meet at the pole even when their equations look different. Count distinct points, not representations.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (counting intersections of two polar curves)

Intersections of $r_1=f(\theta)$ and $r_2=g(\theta)$ occur where $f(\theta)=g(\theta)$, where $f(\theta)=-g(\theta+\pi)$, or at the pole when each curve passes through it.

## Proof

A point has many polar descriptions, so equality of the radius functions at one angle is sufficient but not necessary: $(r,\theta)$ and $(-r,\theta+\pi)$ are the same point. Hence a common point arises either from equal radii at one angle or from opposite radii at angles differing by $\pi$. The pole is special because every angle describes it, so it need not appear as a solution of either equation.

## Worked example

Intersect $r=1+\cos\theta$ and $r=1-\cos\theta$.

**Step 1.** Equal radii: $1+\cos\theta=1-\cos\theta$ gives $\cos\theta=0$, so $\theta=\frac{\pi}{2},\frac{3\pi}{2}$ with $r=1$.

**Step 2.** Opposite radii: $1+\cos\theta=-(1-\cos(\theta+\pi))=-(1+\cos\theta)$ gives $1+\cos\theta=0$, that is $\theta=\pi$ with $r=0$, the pole.

**Step 3.** The pole is also reached by the second curve at $\theta=0$.

**Answer.** Three intersections: $(1,\pi/2)$, $(1,3\pi/2)$ and the pole.

**Check.** In Cartesian form the curves are the circles centred at $(\frac12,0)$ and $(-\frac12,0)$ with radius $\frac12$, which meet exactly at the origin and at $(0,\pm1)$.

### Common mistake

Reporting only the solutions of $f=g$ and losing the pole, which is the most commonly missed intersection.
