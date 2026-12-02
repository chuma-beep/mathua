# Local and global minima

A local minimum beats every nearby feasible point, while a global minimum beats every feasible point. The two coincide for convex problems, and they can differ sharply otherwise. Most algorithms can only certify local behaviour, so knowing which claim a method supports is part of reading its output.

## Comparing values

To compare two candidates, evaluate the objective at each and order the numbers. This settles which is lower, but not which is global, because a third point may be lower still. Comparison is still the basic operation behind every branch and bound and every grid search, where a bound supplies the missing guarantee.

## Identifying a global minimum

A global minimum is certified either by an argument that covers the whole feasible set or by an exhaustive bound. For a convex objective over a convex set, any stationary point is global. For a finite candidate set, the smallest evaluated value is global by exhaustion. Without one of those two structures, a computed point is a candidate and should be described as one.

## Local versus global

A point can be locally minimal and not globally minimal, and the standard picture is a landscape with two valleys of different depths. Local information, a gradient and a Hessian, cannot see the other valley. Methods that escape use restarts, random perturbations or a global bound, and each of those is a statement about how the search covers the space rather than about the local condition.

The distinction decides what a result means. Reporting a local minimum as the minimum is a modelling claim that the objective has one valley, and that claim needs its own justification.

## Worked example

Classify the stationary points of \(f(x)=x^3-3x\) on \([-2,2]\).

**Step 1. Differentiate.** \(f'(x)=3x^2-3=3(x-1)(x+1)\), so the stationary points are \(x=\pm 1\).

**Step 2. Evaluate everything.** \(f(1)=-2\), \(f(-1)=2\), and at the endpoints \(f(-2)=-2\), \(f(2)=2\).

**Step 3. Compare.** The smallest value is \(-2\), reached at both \(x=1\) and \(x=-2\). The largest is \(2\), reached at \(x=-1\) and \(x=2\).

**Answer.** \(x=1\) is a local minimum and \(x=-2\) is a global minimum, tied with it. \(x=-1\) is only a local maximum.

**Check.** \(f''(1)=6>0\) confirms the local minimum; \(f(0)=0>-2\) shows the value near \(x=1\) rises.

## Theorem

On a closed interval, a global minimum of a differentiable function is either a stationary point, an endpoint or a point where the derivative fails to exist. This catalogue is exhaustive, so a search over those candidates cannot miss the optimum.

### Common mistake

Assuming a local minimum is the answer. Every basin has a bottom, and in a nonconvex problem the bottom of one basin routinely sits far above the true minimum.
