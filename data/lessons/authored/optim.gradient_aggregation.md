# Gradient aggregation

Aggregation combines several sample gradients before a step. A larger batch lowers variance, and the way the batch is formed decides whether the saving comes from averaging or from correlation.

## Batch averaging

The variance of a mean of independent samples falls with the batch size. Doubling the batch halves the variance, so the standard deviation falls by the square root of two.

## Correlated samples

When samples are correlated the variance falls more slowly than the batch size suggests. The effective sample size is the batch size divided by one plus the average correlation, which is the number that matters for the step.

## Cost accounting

Aggregation spends the same sample budget as several single steps but produces one direction. It is worthwhile when the step is expensive, for example when the update touches a large matrix.

To check your understanding, average independent samples, account for correlation and spend one budget.

Aggregation is the simplest variance reduction and the baseline against which snapshot and control-variate methods are measured.

## Worked example

Compare aggregating four sample gradients sequentially and in parallel.

**Step 1. Sequential average.** Four gradients \(1,3,5,7\) average to \(4\), with variance \(\sigma^2/4\).

**Step 2. Parallel average.** The same average is computed on four workers in one round, with the same variance and a quarter of the wall-clock time.

**Step 3. Step size.** The step uses the average, so its noise is halved relative to a single sample.

**Answer.** Aggregation reduces variance by the batch size regardless of the arrangement; the arrangement changes only the time.

**Check.** Unequal batch sizes across workers bias the average unless the contributions are weighted by their sizes.

## Theorem

Averaging \(b\) independent gradients reduces variance by \(b\) and leaves the mean unchanged. Weighted averaging is required when batches differ in size, and the variance of the weighted average is the weighted sum of the individual variances.

### Common mistake

Averaging gradients computed at different parameters. Only gradients evaluated at the same point aggregate into an estimate of that point's gradient.
