# Lasso regression

Lasso regression adds an L1 penalty to least squares. The penalty shrinks coefficients and can set some of them exactly to zero.

## The L1 penalty

The L1 penalty is lambda times the sum of the absolute values of the weights. It grows linearly with each weight rather than quadratically. The penalty value is computed before the data term is combined with it.

## Soft thresholding

In one dimension the lasso coefficient is the soft threshold of the least-squares correlation. Values inside the band from minus lambda to lambda become zero. Values outside the band shrink toward zero by lambda.

## The objective

The full objective is one half of the squared residual plus the L1 penalty. Doubling it clears the fraction and gives the residual squared plus twice lambda times the absolute weight. This is the integer form used in the exercises.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

A complete answer names the relation, substitutes the quantities in the question and states the result in the language of the concept. Where a second computation is available, compare the two results before moving on.

## Theorem (the L1 penalty produces exact zeros)

Minimising $\|Xw-y\|^2+\lambda\|w\|_1$ has the coordinate solution $w_j=S(\rho_j,\lambda)/\|x_j\|^2$ with soft threshold $S(z,\lambda)=\mathrm{sign}(z)\max(|z|-\lambda,0)$, so coefficients below the threshold are set exactly to zero.

## Proof

For a single coordinate with the others fixed, the objective is a quadratic in $w_j$ plus $\lambda|w_j|$. The subgradient condition is $2\|x_j\|^2w_j-2\rho_j+\lambda\,\partial|w_j|=0$; for $w_j>0$ the subgradient is 1, giving $w_j=(\rho_j-\lambda/2)/\|x_j\|^2$, and the zero solution is optimal whenever $|\rho_j|\le\lambda/2$. The kink at zero is what makes the solution exactly zero rather than merely small.

## Worked example

**Step 1.** $\rho=3$, $\lambda=1$, $\|x\|^2=1$: $w=S(3,1)=2$.
**Step 2.** $\rho=0.5$: $S(0.5,1)=0$.
**Step 3.** $\rho=-4$: $S(-4,1)=-3$.

**Answer.** coefficients $2$, $0$ and $-3$.

**Check.** The middle coordinate is exactly zero, not $0.5-\lambda$, because the soft threshold clips at the kink.

### Common mistake

using a smooth approximation to the L1 penalty and expecting sparsity; the approximation gives small coefficients but rarely exact zeros.
