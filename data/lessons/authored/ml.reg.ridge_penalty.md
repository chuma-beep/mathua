# The ridge penalty

## The L2 term

Ridge regression adds a penalty to the loss:

\[
\lambda\sum_i w_i^2.
\]

The penalty grows with the square of each weight, so the training step is pulled toward smaller weights, and the strength \(\lambda\) decides how much. A weight of 3 and 4 with \(\lambda = 2\) contributes \(2(9 + 16) = 50\) to the loss.

The penalty is added to the loss being minimised, so it competes with fitting the data rather than replacing it.

## Why shrink the weights

Large weights make a model sensitive: a small change in an input moves the output a long way. Shrinking them trades a little training accuracy for a model that generalises, which is the same trade the whole of regularisation is about.

Ridge never sets a weight exactly to zero, because the penalty's slope near zero is small. That is the difference from lasso, whose absolute-value penalty has a corner at zero and therefore selects features by dropping them.

## Ridge against lasso

For correlated inputs, ridge tends to share the weight between them while lasso picks one and drops the other. Which is better depends on whether the question is how much each feature contributes or which features matter at all.

Both are one line added to the loss, and both are worth trying before anything more complicated.

## Theorem (the ridge penalty is a constraint on the norm)

Minimising $\|Xw-y\|^2+\lambda\|w\|^2$ is equivalent to minimising the residual subject to $\|w\|^2\le t$ for a value of $t$ determined by $\lambda$; the solution path is continuous in $\lambda$ and shrinks monotonically to zero.

## Proof

The Lagrangian of the constrained problem is the penalised objective with a multiplier, so the two problems have the same stationary points for matched parameters. The solution $(X^{\mathsf T}X+\lambda I)^{-1}X^{\mathsf T}y$ is a continuous function of $\lambda$ because the inverse is, and its norm decreases because the added $\lambda I$ shrinks every singular direction by a factor $1/(1+\lambda/s_i^2)$.

## Worked example

**Step 1.** One feature, $X^{\mathsf T}X=1$, $X^{\mathsf T}y=2$.
**Step 2.** $\lambda=0$: $w=2$; $\lambda=1$: $w=1$; $\lambda=3$: $w=0.5$.
**Step 3.** As $\lambda\to\infty$, $w\to0$.

**Answer.** shrinkage $2,1,0.5$ for $\lambda=0,1,3$.

**Check.** The ratio $w(\lambda)=2/(1+\lambda)$ traces the whole path, decreasing monotonically.

### Common mistake

standardising the features before penalising; otherwise the penalty falls unequally on columns measured in different units.
