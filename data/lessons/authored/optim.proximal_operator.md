# Proximal operators

A proximal operator returns the point that balances a small step on a function against closeness to a given point.

## The definition

The operator minimises the function plus one over twice a step times the squared distance to the input. It exists even when the function is not differentiable.

## A quadratic example

For a quadratic the operator is a scaled average of the input and the minimiser. The step decides how far the result moves.

## Why it helps

The operator handles the nonsmooth part exactly, so the smooth part can be graded separately. This is the basis of proximal gradient methods.

To check your understanding, write the proximal objective, apply the formula and split smooth and nonsmooth.

A proximal operator is a small optimisation solved exactly inside a larger iteration.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compute the proximal operator of \(f(x)=|x|\) with step \(1\) at \(v=3\) and \(v=0.5\).

**Step 1. Definition.** \(\mathrm{prox}(v)=\arg\min_x\tfrac12(x-v)^2+|x|\).

**Step 2. At \(v=3\).** The minimum over \(x\ge0\) is at \(x=2\), with value \(0.5+2=2.5\), and over \(x\le0\) at \(x=0\) with value \(4.5\). So \(\mathrm{prox}(3)=2\).

**Step 3. At \(v=0.5\).** The positive branch gives \(x=-0.5\), inadmissible, and the negative branch gives \(x=0\) with value \(0.125\), better than \(0.5\). So \(\mathrm{prox}(0.5)=0\).

**Answer.** \(\mathrm{prox}(3)=2\) and \(\mathrm{prox}(0.5)=0\).

**Check.** The rule \(\mathrm{sign}(v)\max(|v|-1,0)\) gives exactly those values.

## Theorem

The proximal operator of a closed proper convex function is single-valued, firmly nonexpansive and exists for every \(v\). It is the resolvent of the subdifferential, and a fixed point of the proximal map is a minimiser of \(f\).

### Common mistake

Applying the proximal operator without the step scale. For \(f\) scaled by \(t\) the shrinkage is \(t\lambda\), and forgetting the factor silently changes the regularisation strength.
