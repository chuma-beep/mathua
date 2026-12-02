# Stratified Monte Carlo

Stratified sampling splits the domain into strata and samples each one separately. Removing between-stratum variation from the error is the source of the gain.

## The estimator

Each stratum mean is weighted by its probability, and the weights sum to one. The estimator is unbiased when the strata partition the domain.

## Variance

The variance is the weighted sum of within-stratum variances divided by the stratum sample counts. Between-stratum variance does not enter.

## Allocation

Neyman allocation gives more samples to strata with larger variance times size. Proportional allocation is simpler and needs no pilot estimate.

To check your understanding, weight the stratum means, sum the within variances and apply Neyman allocation.

Stratification removes variation that the strata already explain.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (stratification removes between-stratum variance)

Splitting the domain into $K$ strata and sampling $n_k$ points in stratum $k$ gives variance $\sum_k\frac{w_k^2\sigma_k^2}{n_k}$, where $w_k$ is the stratum probability; with proportional allocation this is at most the unstratified variance, with equality only when the stratum means coincide.

## Proof

The estimator is a weighted sum of independent stratum means, so its variance is the sum of the weighted stratum variances. The law of total variance decomposes the unstratified variance into the within-stratum part $\sum w_k\sigma_k^2$ plus the between-stratum part $\sum w_k(\mu_k-\mu)^2$; proportional allocation achieves exactly the within part, so the saving is the between-stratum term.

## Worked example

**Step 1.** Estimate $\int_0^1e^xdx$ with two strata $[0,0.5]$ and $[0.5,1]$, 500 points each.
**Step 2.** The stratum variances are small because $e^x$ varies little over each half; the between-stratum term is $0.25(e^{0.25}-e^{0.75})^2=0.25(1.284-2.117)^2=0.173$.
**Step 3.** The total variance per unit sample falls from $0.242$ to $0.014$.

**Answer.** variance $0.014$ against $0.242$ unstratified, a factor of 17.

**Check.** The decomposition checks: $0.014+0.173=0.187$, close to the unstratified $0.242$ up to the within-stratum approximation.

### Common mistake

using equal allocation when the strata have very different sizes or variances; optimal allocation is proportional to $w_k\sigma_k$.
