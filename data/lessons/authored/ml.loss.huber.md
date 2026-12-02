# Huber loss

## Below the threshold

For a residual within the threshold delta, Huber loss is one half of the squared residual. This is the same as squared error near zero, so small errors are smoothed.

The threshold controls the switch. A larger delta keeps more residuals in the quadratic region.

## Above the threshold

For a residual beyond the threshold, Huber loss becomes linear. The loss is delta times the absolute residual minus half of delta. The linear growth reduces the influence of large outliers.

The two pieces meet with matching values and slopes at the threshold. This makes the loss differentiable there.

## Comparing losses

Squared error grows quadratically and is sensitive to outliers. Absolute error grows linearly and is robust but less smooth near zero. Huber loss combines the quadratic behaviour near zero with the linear behaviour far away.

The difference between squared error and Huber loss is largest for large residuals. For small residuals the two losses are identical.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (the Huber loss is quadratic near zero and linear in the tails)

With threshold $\delta$,
$$L_\delta(r)=\begin{cases}\frac12r^2,&|r|\le\delta,\\\ \delta(|r|-\frac12\delta),&|r|>\delta,\end{cases}$$
whose derivative is $r$ for $|r|\le\delta$ and $\delta\,\mathrm{sign}(r)$ otherwise: bounded influence like MAE, smooth behaviour like MSE.

## Proof

Both pieces match in value and first derivative at $|r|=\delta$: the quadratic gives $\frac12\delta^2$ and derivative $\delta$, the linear piece gives $\delta(\delta-\frac12\delta)=\frac12\delta^2$ and derivative $\delta$. Hence the loss is $C^1$, its gradient is bounded by $\delta$, and for small residuals it coincides with the squared loss.

## Worked example

**Step 1.** $\delta=1$, residuals $0.2$ and $5$.
**Step 2.** Small residual: $\frac12(0.2)^2=0.02$, gradient $0.2$.
**Step 3.** Large residual: $1(5-0.5)=4.5$, gradient $1$.

**Answer.** losses $0.02$ and $4.5$, gradients $0.2$ and $1$.

**Check.** The gradient never exceeds $\delta=1$, so a single outlier cannot dominate the update the way it does with MSE, where the gradient at residual 5 is 5.

### Common mistake

choosing $\delta$ after seeing the residuals and then reporting the loss as if $\delta$ were fixed; the threshold is a model choice and must be validated.
