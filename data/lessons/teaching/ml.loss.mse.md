# Mean Squared Error Loss

**Mean squared error:** For predictions $y$ and targets $t$ over $n$ samples, $\text{MSE} = (1/n)\sum (y_i - t_i)^2$: the average squared distance. It is non-negative, zero only at perfect prediction, and punishes large errors more than small ones.

## Worked: MSE of two predictions

Take predictions $[0, 1]$ against targets $[1, 1]$:
1. Square each error: $(0-1)^2 = 1$ and $(1-1)^2 = 0$.
2. Add them: $1 + 0 = 1$.
3. Divide by $n=2$: MSE $= 0.5$.

So doubling one error from 1 to 2 would quadruple its contribution from 1 to 4, large misses dominate the loss.

## Worked: one gradient step

Minimize $(1/2)(y-t)^2$ with prediction $y=2$, target $t=3$, learning rate 0.1:
1. Differentiate: $d/dy\, (1/2)(y-t)^2 = y - t$, so the gradient is $2 - 3 = -1$.
2. Step against the gradient: $y \leftarrow 2 - 0.1\cdot(-1) = 2.1$.
3. Recheck the loss: $(2.1-3)^2 = 0.81$, down from 1, the negative gradient pointed at the target.

So the gradient $y - t$ always points from target back to prediction, and descending it pulls predictions toward targets.

## When MSE is the wrong loss

MSE measures Euclidean distance for continuous targets, so on classification it is flat when confidently wrong: prediction 0.1 for label 1 gives MSE 0.81, barely worse than predicting 0.5. Cross-entropy instead grows without bound there, which is why classification uses it.

## Theorem (mean squared error is the likelihood loss for Gaussian noise)

For predictions $\hat y_i$ and targets $y_i$,
$$\mathrm{MSE}=\frac1n\sum_i(\hat y_i-y_i)^2,$$
whose gradient with respect to a parameter $w$ is $\frac2n\sum_i(\hat y_i-y_i)\frac{\partial\hat y_i}{\partial w}$. Minimising it is maximum likelihood when the targets are Gaussian with common variance.

## Proof

Differentiating the sum of squares term by term gives the gradient. For the likelihood statement, the Gaussian log-likelihood is $-\frac1{2\sigma^2}\sum(y_i-\hat y_i)^2-\frac n2\log(2\pi\sigma^2)$, which differs from the negative MSE by a positive factor and a constant, so the maximiser coincides.

## Worked example

**Step 1.** Targets $2,4,6$ with predictions $2.5,4.5,5.5$.
**Step 2.** Residuals $0.5,0.5,-0.5$, squares $0.25,0.25,0.25$.
**Step 3.** MSE $=0.75/3=0.25$, RMSE $=0.5$.

**Answer.** $\mathrm{MSE}=0.25$ and $\mathrm{RMSE}=0.5$.

**Check.** The residual scale is half a unit, and the RMSE reports exactly that, which is why it is quoted in the units of the target.

### Common mistake

comparing MSE values across datasets measured in different units; the squaring makes the number scale-dependent.
