# Primal-dual interior-point methods

Primal-dual methods treat the primal point, the slacks and the multipliers as unknowns and drive the complementarity products to the parameter together.

## The residuals

Three residuals measure stationarity, feasibility and complementarity. A step must reduce all three, and the complementarity residual is the one the parameter controls directly.

## The Newton system

Linearising the residuals gives a system whose matrix is the KKT matrix with a diagonal complementarity block. The block changes each iteration, so the factorisation is rebuilt each time.

## The step length

A fraction-to-the-boundary rule keeps slacks and multipliers positive. The same length applies to both, which is why the iterate stays inside the cone.

To check your understanding, evaluate the complementarity residual, count the unknowns and respect positivity.

A primal-dual method is Newton's method on a perturbed KKT system, with the perturbation driven to zero.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Solve the perturbed system for "minimise \(x\) subject to \(x-s=1\), \(s\ge0\)" at parameter \(\mu=1\).

**Step 1. Write the conditions.** \(x-s=1\), the dual residual is satisfied with multiplier \(1\), and \(xs=\mu\).

**Step 2. Eliminate \(s\).** \(s=x-1\), so \(x(x-1)=1\), giving \(x^2-x-1=0\).

**Step 3. Take the positive root.** \(x=(1+\sqrt5)/2\approx1.618\) and \(s\approx0.618\).

**Answer.** The point \((x,s,\lambda)=(1.618,0.618,1)\) satisfies all three conditions at \(\mu=1\).

**Check.** \(xs=1.618\cdot0.618=1.000\), and \(x-s=1.000\), both to three decimals.

## Theorem

Primal-dual methods solve the perturbed KKT system with \(s_i\lambda_i=\mu\) in place of \(s_i\lambda_i=0\). As \(\mu\to0\) the iterates converge to a primal-dual optimal triple, with the duality gap equal to \(m\mu\).

### Common mistake

Driving only the primal residual to zero. The complementarity residual is the one that measures the gap, and a small primal residual alone proves nothing about optimality.
