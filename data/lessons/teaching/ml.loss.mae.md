# Mean Absolute Error

**Mean absolute error:** For residuals $r_i = y_i - \hat{y}_i$, the mean absolute error is $(1/n)\sum |r_i|$. It is the average size of the miss, in the units of the target, with no square to amplify large errors.

## The average absolute residual

Absolute value makes every residual positive, so errors in opposite directions cannot cancel. The mean keeps the result on the scale of the data: an MAE of 3 means the predictions are typically 3 units away, regardless of whether the misses are above or below.

## Worked: MAE of four residuals

1. Residuals 1, -2, 3 and 0.
2. Absolute values 1, 2, 3 and 0 sum to 6.
3. Divide by 4: MAE = 1.5.

## When MAE beats MSE

Squaring gives an outlier a weight proportional to its size squared, so one bad point can dominate the fit. Absolute loss grows linearly and is therefore robust to outliers, which is why the least-squares lesson points at it. The cost is that the absolute value is not differentiable at zero, so the minimiser is found by linear programming or subgradient methods rather than a closed form.

## Theorem (mean absolute error is robust but not differentiable at zero)

$\mathrm{MAE}=\frac1n\sum_i|\hat y_i-y_i|$ has subgradient $\frac1n\sum_i\mathrm{sign}(\hat y_i-y_i)\frac{\partial\hat y_i}{\partial w}$, equal to the gradient wherever no residual is zero; its minimiser is the conditional median.

## Proof

The derivative of $|r|$ is $\mathrm{sign}(r)$ for $r\neq0$, and any value in $[-1,1]$ is a subgradient at zero. For a constant predictor the objective is $\sum|y_i-c|$, whose subgradient is the count of targets above $c$ minus the count below; this vanishes exactly when half the mass lies on each side, that is at a median. The squared loss gives the mean by the same argument with $2(y_i-c)$.

## Worked example

**Step 1.** Targets $2,4,6,100$ with predictions all equal to 4.
**Step 2.** Absolute residuals $2,0,2,96$, MAE $=100/4=25$.
**Step 3.** MSE $=(4+0+4+9216)/4=2306$, dominated by one point.

**Answer.** MAE 25 against MSE 2306 on the same predictions.

**Check.** The outlier contributes 96 to the absolute sum but 9216 to the squared sum, which is the robustness comparison in one line.

### Common mistake

using MAE and reporting the result as if it were on the squared scale; the units differ and the two losses are not comparable numerically.
