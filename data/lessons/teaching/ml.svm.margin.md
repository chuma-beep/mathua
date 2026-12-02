# Support vector machines and margins

## The maximum-margin idea

A support vector machine separates two classes with a hyperplane and chooses the hyperplane whose margin is as wide as possible. The margin is the gap between the two parallel supporting hyperplanes, one touching the closest point of each class.

For a weight vector w and bias b, the decision boundary is the set of points with w dot x + b = 0. Scaling w and b does not change that boundary, so the scale is fixed by requiring the closest training points to satisfy |w dot x + b| = 1.

## Computing the margin

The distance from a point to the boundary is |w dot x + b| divided by the norm of w. With the closest points at distance one in the scaled expression, the full margin width becomes 2 divided by the norm of w.

Maximising the margin is therefore the same as minimising the squared norm of w subject to the constraint that every training point lies on the correct side and outside the margin.

## Support vectors and slack

Only the points that lie exactly on the margin, or violate it in the soft-margin version, influence the solution. These are the support vectors, and removing any other training point leaves the fitted boundary unchanged.

The soft-margin parameter C controls the tradeoff between a wide margin and the penalty paid for points that fall inside the margin or on the wrong side. A small C tolerates more violations, while a very large C approaches the hard-margin solution.

## Theorem (the maximum margin is 2 over the norm of w)

For a separating hyperplane $w^{\mathsf T}x+b=0$ with $\|w\|=1$, the distance from a point to the plane is $|w^{\mathsf T}x+b|$; imposing $y_i(w^{\mathsf T}x_i+b)\ge1$ makes the margin $2/\|w\|$, so maximising it is minimising $\|w\|^2$.

## Proof

The distance from $x_i$ to the plane is $|w^{\mathsf T}x_i+b|/\|w\|$. Rescaling $(w,b)$ does not change the plane, so set the scale by requiring the closest points to satisfy $y_i(w^{\mathsf T}x_i+b)=1$; then the distance is $1/\|w\|$ on each side and the total margin is $2/\|w\|$. Maximising it is equivalent to minimising $\frac12\|w\|^2$.

## Worked example

**Step 1.** Points $(1,1)$ with $y=+1$ and $(-1,-1)$ with $y=-1$.
**Step 2.** The plane $x_1+x_2=0$ has $w=(1,1)$, $\|w\|=\sqrt2$, margin $2/\sqrt2=1.414$.
**Step 3.** The constraints are satisfied with equality at both points.

**Answer.** margin $1.414$ with $w=(1,1)$ and $b=0$.

**Check.** The distance from $(1,1)$ to the line $x_1+x_2=0$ is $2/\sqrt2=1.414$, which is the margin, and both points are support vectors.

### Common mistake

maximising the margin without fixing the scale of $(w,b)$; the margin $2/\|w\|$ can then be made arbitrarily large by shrinking $w$.
