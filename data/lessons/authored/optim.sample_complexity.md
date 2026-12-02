# Sample complexity

Sample complexity counts the samples needed to reach a target accuracy. It separates the statistical cost from the computational one.

## The convex rate

For a strongly convex objective with bounded variance the sample cost to reach an accuracy is proportional to one over the accuracy. The constant holds the condition number and the variance.

## The batch trade

A larger batch reduces variance but costs more per step. The total sample count is steps times batch size, and the best split depends on the regime.

## The nonconvex rate

Without convexity the guarantee is stationarity and the sample cost scales as one over the accuracy squared. That gap is the price of the weaker target.

To check your understanding, read the inverse accuracy, multiply steps by batch and square the accuracy.

Sample complexity is the currency of stochastic optimisation, and the target decides the exchange rate.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Estimate the samples needed for expected error \(0.04\) on a \(\mu=1\) strongly convex problem with variance \(4\).

**Step 1. Use the rate.** The per-sample error is about \(\sigma^2/(\mu n)\) for empirical risk minimisation.

**Step 2. Set it to the target.** \(4/n=0.04\), so \(n=100\).

**Step 3. Compare with the iteration route.** An optimisation route needs \(O(1/\epsilon)\) iterations, about \(25\) here, but each iteration is cheaper than a full data pass.

**Answer.** A hundred samples bring the statistical error to the target; the optimisation error is a separate budget.

**Check.** Doubling the target to \(0.08\) halves the requirement to \(50\), which is the expected inverse relation.

## Theorem

Statistical and optimisation error add: total error is bounded by a term in \(1/\sqrt n\) plus a term in the optimisation accuracy. Sample complexity counts the samples for the first, iteration complexity the steps for the second, and quoting one without the other describes half the bill.

### Common mistake

Scaling the sample size with the dimension blindly. The dependence is through the variance and curvature, and benign directions cost almost nothing.
