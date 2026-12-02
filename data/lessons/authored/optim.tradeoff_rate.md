# Trade-off rates

A trade-off rate states how much of one objective must be given up to improve another. It is the local slope of the front.

## Marginal rate

Along the front the rate is the change in one objective divided by the change in the other. At a smooth point it is the derivative of the front.

## Units

A rate inherits the units of the two objectives. Comparing rates across pairs therefore requires a common unit or a normalisation.

## Reading a front

Two nearby front points give a finite-difference slope. A shallow slope means the second objective is cheap to improve and a steep slope means it is expensive.

To check your understanding, compute a slope, attach units and use two points.

A trade-off rate is what a decision maker actually reads off a front.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compute the trade-off rate at \(x=1.5\) for \(f_1=x\) and \(f_2=(x-2)^2\).

**Step 1. Gradients.** \(f_1'=1\) and \(f_2'=2(1.5-2)=-1\).

**Step 2. Rate.** The rate is the ratio of marginal changes, \(\mathrm df_2/\mathrm df_1=-1\).

**Step 3. Interpret.** One more unit of \(f_1\) costs one unit of \(f_2\) locally.

**Answer.** The local exchange rate is \(1:1\) at that point, and it changes as \(x\) moves because the second objective is curved.

**Check.** At \(x=1\) the rate is \(-2\), and at \(x=1.9\) it is \(-0.2\), which matches the curvature.

## Theorem

At a smooth Pareto point the trade-off rate between two objectives equals the negative ratio of their multipliers, \(-\lambda_1/\lambda_2\), which is also the slope of the front at that point. It is a local quantity and a global statement needs the whole front.

### Common mistake

Quoting a single trade-off rate as if it held everywhere. The rates change along the front, and a decision made at one point does not transfer to another.
