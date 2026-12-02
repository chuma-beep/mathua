# Bagging and Random Forests

**Bagging:** Train many copies of a model on bootstrap samples of the training data and average their predictions. **Random forests** add a random subset of features at each split, which decorrelates the trees further.

## Many trees, averaged

A single deep tree has low bias and high variance: small changes in the data move the splits and the predictions. Averaging many such trees keeps the low bias and cancels part of the variance, provided the trees' errors are not perfectly correlated.

## Worked: variance cancellation

1. Take $B$ trees, each with prediction variance $v$ and pairwise correlation $\rho$.
2. The variance of their average is $\rho v + (1-\rho)v/B$.
3. As $B$ grows the second term vanishes, but the first remains, so decorrelating the trees matters more than adding more of them.

## Random forests and boosting

A random forest is bagging plus feature subsampling, and it is trained in parallel. Boosting is sequential: each new weak learner fits the residual errors of the current ensemble, which reduces bias rather than only variance. Bagging is the safer default on noisy data; boosting often wins on clean tabular data but needs careful learning rates and validation.

## Theorem (bagging reduces variance by averaging decorrelated trees)

Averaging $B$ predictors each with variance $\sigma^2$ and pairwise correlation $\rho$ gives variance $\rho\sigma^2+(1-\rho)\sigma^2/B$, so the benefit is limited by the correlation and disappears as $\rho\to1$; random forests reduce $\rho$ by restricting the features considered at each split.

## Proof

The variance of an average is $\frac1{B^2}\sum_{i,j}\mathrm{Cov}(f_i,f_j)=\frac1{B^2}(B\sigma^2+B(B-1)\rho\sigma^2)$, which simplifies to the stated expression. As $B$ grows the second term vanishes and the first remains, so decorrelating the trees through feature subsampling is what makes the ensemble effective.

## Worked example

**Step 1.** Single tree variance 0.04, correlation between trees 0.1.
**Step 2.** With 100 trees the variance is $0.004+0.9(0.0004)=0.00436$.
**Step 3.** With correlation 0.5 it is $0.02+0.0002=0.0202$.

**Answer.** variance $0.00436$ at $\rho=0.1$ and $0.0202$ at $\rho=0.5$.

**Check.** The floor $\rho\sigma^2$ is $0.004$ and $0.02$ respectively, which is what the computed values approach as $B$ grows.

### Common mistake

adding more trees to a fully correlated ensemble; the variance stops improving at the correlation floor.
