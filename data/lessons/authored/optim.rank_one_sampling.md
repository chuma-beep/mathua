# Rank-one sampling

Some objectives are sums of rank-one terms, as in matrix factorisation. Sampling a row or column updates one factor block and leaves the other fixed, which makes each step cheap.

## The term structure

Each observation contributes an outer product of a row feature and a column feature. A sampled term touches one row and one column, so the gradient of the step is sparse in the factor matrices.

## The step

The sampled gradient is applied to the two touched blocks. Unsampled rows keep their values, which is what makes the update cheap and also what introduces the sampling noise.

## The variance

Variance depends on how unevenly the observations cover the matrix. Uniform sampling is unbiased but slow on skewed data, and weighted sampling by row or column norms is the usual remedy.

To check your understanding, form an outer product, apply the sampled gradient and expect skew from coverage.

Rank-one sampling shows how structure in the objective, not only in the sampler, controls the cost and the noise of a stochastic method.

## Worked example

Sample one row of a \(100\times100\) matrix factorisation objective.

**Step 1. Full objective.** Sum of squared errors over ten thousand entries.

**Step 2. Row sample.** One row holds a hundred entries, so the step costs a hundredth of a full pass, and the estimator is scaled by the number of rows.

**Step 3. Variance.** Rows differ, so the estimator's variance depends on how representative the row is, which is what row weighting corrects.

**Answer.** The sample gives an unbiased estimate of the full gradient at a hundredth of the cost, with variance controlled by the row norms.

## Theorem

Sampling a rank-one term with probability proportional to its squared norm minimises the variance of the resulting estimator. Uniform sampling is unbiased but can be arbitrarily worse when the terms differ in scale.

### Common mistake

Ignoring the scaling factor. A single sampled term must be multiplied by the number of terms to estimate the sum, and omitting the factor shrinks every step.
