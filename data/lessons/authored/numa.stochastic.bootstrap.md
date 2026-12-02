# The bootstrap

The bootstrap estimates sampling variability by resampling the observed data. It replaces an analytic standard error with the spread of many resampled statistics.

## The procedure

Draw B samples of size n with replacement from the data, compute the statistic on each and use the spread of the replicates. The original sample stands in for the population.

## Standard error

The bootstrap standard error is the standard deviation of the replicates. It converges to the usual estimate as B grows.

## Limits

The method fails for extreme order statistics and for dependent data without a suitable resampling scheme. A block bootstrap preserves dependence.

To check your understanding, resample with replacement, take the replicate spread and recognise an order statistic.

The bootstrap treats the sample as a stand-in population and resamples it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the bootstrap estimates the sampling distribution by resampling)

Drawing $B$ resamples with replacement from the observed data and recomputing the statistic gives an estimate of its sampling distribution; the bootstrap standard error is the sample standard deviation of the $B$ replicates, with relative accuracy $O(1/\sqrt B)$.

## Proof

The empirical distribution puts mass $1/n$ on each observation and is a consistent estimator of the population distribution. The sampling distribution of a statistic is a functional of the population distribution, so evaluating that functional at the empirical distribution gives a consistent estimator of it. The Monte Carlo error in evaluating the functional is $O(1/\sqrt B)$ because it is an average over independent resamples.

## Worked example

**Step 1.** Sample of 20 values with mean $4.2$ and standard deviation $1.8$.
**Step 2.** The usual standard error of the mean is $1.8/\sqrt{20}=0.402$.
**Step 3.** With $B=1000$ resamples the bootstrap standard error comes out at $0.41$, and the bootstrap percentile interval is $(3.4,\,5.0)$.

**Answer.** bootstrap standard error $0.41$ against the formula $0.402$.

**Check.** The bootstrap makes no normality assumption, yet agrees with the formula here because the sample is not badly skewed.

### Common mistake

bootstrapping a statistic that is not smooth in the data, such as the maximum; the resampling distribution of an extreme value is then inconsistent.
