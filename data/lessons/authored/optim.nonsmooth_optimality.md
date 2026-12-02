# Nonsmooth optimality

When a function has kinks, a zero gradient is not necessary for optimality. The subdifferential replaces the gradient.

## The condition

Zero must belong to the subdifferential at an unconstrained minimum. For a smooth function this reduces to a zero gradient.

## Kinks

At a kink the subdifferential is an interval or a set. An optimum can sit exactly at the kink with no gradient defined there.

## Constrained form

With constraints the condition combines the subdifferential with the normal cone of the feasible set. The sum must contain zero.

To check your understanding, check zero membership, compute a subdifferential and form a normal cone.

Nonsmooth optimality replaces an equation with a set-membership test.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(x)=|x|+|x-1|\).

**Step 1. Differentiate between the kinks.** For \(0<x<1\), \(f'=1-1=0\). For \(x<0\), \(f'=-2\). For \(x>1\), \(f'=2\).

**Step 2. Apply the subgradient test.** Zero belongs to \(\partial f(x)\) exactly on \([0,1]\).

**Answer.** Every point of \([0,1]\) is optimal, with value \(1\).

**Check.** At \(x=2\) the value is \(3\), and at \(x=0.5\) it is \(0.5+0.5=1\), so the interval is indeed flat.

## Theorem

For a convex function, \(x^*\) minimises \(f\) exactly when \(0\in\partial f(x^*)\). Without convexity the condition is necessary for a local minimum only under regularity, and a kink that does not contain zero in its subdifferential is not optimal.

### Common mistake

Looking for a point where the derivative is zero. A kink is the typical minimiser of a nonsmooth function, and the derivative there does not exist.
