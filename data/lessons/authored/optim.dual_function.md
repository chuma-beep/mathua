# The Lagrange dual function

The Lagrange dual function takes multipliers and returns the smallest value of the Lagrangian over the primal variables. For any multipliers that keep the constraints penalized in the right direction, that value is a lower bound on the primal optimum. Maximizing the bound over the multipliers is the dual problem.

## Evaluating the dual function

Form the Lagrangian by adding each constraint multiplied by its multiplier to the objective. For fixed multipliers, minimize over the primal variables. For a quadratic objective the minimizer is available in closed form, so the dual value can be computed exactly. The result is a number for each multiplier vector.

## Minimizing over a primal variable

The minimization may be unbounded below, which makes the dual value minus infinity and that multiplier useless as a bound. Otherwise the stationary point of the Lagrangian gives the minimum, and substituting it back removes the primal variables. The remaining expression depends only on the multipliers.

## Finding a dual bound

Any feasible multiplier vector gives a bound. Evaluating the dual function at several vectors and keeping the largest gives the best bound found. The dual problem is the search for the largest one, and weak duality guarantees it never exceeds the primal optimum.

The dual function turns constraints into prices and produces bounds that can be evaluated without solving the primal. It is the object that both duality theory and decomposition methods act on.

## Worked example

Compute the dual function for "minimise \(x^2\) subject to \(x\ge 1\)".

**Step 1. Write the Lagrangian.** \(L(x,\lambda)=x^2+\lambda(1-x)\) with \(\lambda\ge 0\).

**Step 2. Minimise over \(x\).** The derivative is \(2x-\lambda\), so \(x=\lambda/2\) and \(g(\lambda)=\lambda/2\cdot\lambda+\lambda-\lambda\cdot\lambda/2=\lambda-\lambda^2/4\).

**Step 3. Maximise over \(\lambda\ge0\).** \(g'(\lambda)=1-\lambda/2\), so \(\lambda=2\) and \(g(2)=2-1=1\).

**Answer.** The best dual value is \(1\), equal to the primal minimum \(f(1)=1\).

**Check.** At \(\lambda=1\) the dual value is \(0.75\), and at \(\lambda=3\) it is \(0.75\), both below \(1\) as weak duality requires.

## Theorem

The dual function is a pointwise infimum of affine functions of the multipliers, so it is concave even when the primal problem is not convex. That concavity is what makes the dual a maximisation, whatever the shape of the primal.

### Common mistake

Minimising the Lagrangian over the multipliers instead of over the primal variables. The dual function is already the result of that minimisation; the multipliers are then maximised.
