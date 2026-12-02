# Projected gradient descent

Projected gradient descent takes a gradient step and then projects the result back onto the feasible set. For a convex set the projection is unique and the method inherits the descent guarantee of the unconstrained step. It is the natural method when the feasible set is simple, such as a box or a ball.

## Projecting a point

The projection is the closest feasible point in the Euclidean distance. For a box it clamps each coordinate to its interval. For a ball it scales the point back to the boundary when it lies outside. For a half-space it subtracts the violation along the normal. Each case has a closed form, which is why the method is practical.

## Taking a projected step

Compute the gradient step, then project the result. The objective need not decrease along the raw step, but it decreases along the projected step when the step size is small enough and the set is convex. The projection is what restores feasibility without a constraint solve.

## Testing a bound constraint

At a bound-constrained optimum, a coordinate at its lower bound has a non-negative partial derivative, and one at its upper bound has a non-positive derivative. A coordinate in the interior has a zero derivative. These are the KKT conditions specialized to a box, and they give a cheap optimality test.

Projected gradient is the cheapest way to add constraints when projection is easy. Its optimality test is the KKT condition seen coordinate by coordinate.

## Worked example

Minimise \((x-3)^2\) subject to \(0\le x\le1\) by projected gradient with step \(0.5\), from \(x_0=0.5\).

**Step 1. Gradient.** \(f'(x)=2(x-3)\), so at \(x=0.5\) it is \(-5\).

**Step 2. Take the step.** \(0.5-0.5(-5)=3\).

**Step 3. Project.** The projection of \(3\) onto \([0,1]\) is \(1\).

**Step 4. Repeat.** At \(x=1\) the gradient is \(-4\), the step goes to \(3\) again, and the projection returns \(1\), so the method has converged.

**Answer.** The minimum is at \(x=1\), the boundary the gradient pushes towards, with value \(4\).

**Check.** The unconstrained minimiser is \(3\), which is outside the interval, so the constrained optimum lies on the boundary, and the multiplier is \(2(3-1)=4\), matching the gradient.

## Theorem

At a projected-gradient fixed point \(x\), the point \(x-\eta\nabla f(x)\) projected back onto the feasible set equals \(x\), which is equivalent to the variational inequality \(\nabla f(x)^\top(y-x)\ge0\) for every feasible \(y\). For convex \(f\) that inequality characterises the minimiser.

### Common mistake

Projecting the gradient instead of the new point. The gradient is a direction, and only the candidate point may be moved back into the set.
