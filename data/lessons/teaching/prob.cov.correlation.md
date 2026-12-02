# Correlation

**Correlation:** the covariance rescaled by the two standard deviations, $\rho = Cov(X, Y)/(\sigma_X \sigma_Y)$, which lies between minus one and one.

## Standardising the covariance

Covariance carries the units of the two variables, so its size depends on the scales and is hard to interpret. Dividing by the product of the standard deviations removes the units and confines the result to the interval from minus one to one. Correlation is the scale-free version of the same linear association.

## Worked: from covariance and scales

A pair has covariance six and standard deviations three and five. The correlation is $6/(3 \cdot 5) = 0.4$, a moderate positive linear association. Changing the units of either variable would change the covariance but leave this number untouched, which is the point of standardising.

## Interpreting the sign and size

A correlation of plus or minus one means the pair lies exactly on a line, and a correlation near zero means the linear association is weak. Crucially, a zero correlation does not mean independence, because a purely nonlinear relation can have zero correlation. Correlation measures linear dependence only, and that is both its strength and its limit.

## Theorem (correlation is bounded by one)

$\rho=\mathrm{Cov}(X,Y)/(\sigma_X\sigma_Y)$ lies in $[-1,1]$, with $|\rho|=1$ exactly when $Y=aX+b$ almost surely.

## Proof

Apply Cauchy-Schwarz to the centred variables: $|E[(X-\mu_X)(Y-\mu_Y)]|\le\sqrt{E[(X-\mu_X)^2]E[(Y-\mu_Y)^2]}=\sigma_X\sigma_Y$. Equality in Cauchy-Schwarz forces the centred variables to be proportional, that is $Y-\mu_Y=c(X-\mu_X)$ almost surely, which is a linear relation.

## Worked example

For the first die $X$ and the two-dice sum $Y=X+Z$, compute $\rho$.

**Step 1.** $\mathrm{Cov}=2.9167$.

**Step 2.** $\sigma_X=1.7078$ and $\sigma_Y=\sqrt{5.8333}=2.4152$.

**Step 3.** $\rho=2.9167/(1.7078\cdot2.4152)=2.9167/4.1246=0.7071$.

**Answer.** $\rho=0.7071$.

**Check.** The value equals $1/\sqrt2$, the correlation between a variable and a sum of itself and an independent copy, as the variance decomposition requires.

### Common mistake

reading a high correlation as a causal relation, or as a statement about the size of $Y$ rather than its linear association with $X$.
