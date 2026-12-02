# Importance sampling

Not every sample carries the same information. Importance sampling draws samples from a chosen distribution and reweights them so the estimator stays unbiased.

## The weighted estimator

If a sample is drawn with probability q instead of the uniform p, its contribution is weighted by p over q. The weighted average is unbiased for the original expectation and can have much lower variance.

## Choosing the distribution

A good proposal puts more mass where the integrand is large. The ideal proposal is proportional to the absolute integrand, which is rarely available, so practical schemes use norms or gradient magnitudes as proxies.

## The variance trade

Mismatched weights inflate variance and can make a single sample dominate. Effective sample size measures the damage, and clipping or mixing with the uniform distribution keeps the estimator stable.

To check your understanding, weight by p over q, put mass on large terms and watch effective size.

Importance sampling is the general form of the reweighting idea. Variance reduction methods for gradients are importance sampling over the sample index with an implicit proposal.

## Worked example

Estimate the mean of a function that is large only in a rare region.

**Step 1. Uniform sampling.** If the region has probability \(0.01\) and the function is \(100\) there, a thousand samples see about ten useful draws.

**Step 2. Weighted sampling.** Draw from a distribution that puts probability \(0.1\) on the region and weight each draw by \(p/q\).

**Step 3. Effect.** A thousand samples now see about a hundred useful draws, and the weights restore the correct average.

**Answer.** The estimate is unbiased and its variance falls because the useful region is sampled more often.

**Check.** If \(q=p\) the weights are all one and the method reduces to plain sampling, as it must.

## Theorem

Importance sampling is unbiased whenever the proposal is positive where the target is positive, with weight \(p(x)/q(x)\). The variance is minimised by a proposal proportional to the integrand's magnitude, which is usually not computable, so a heavy-tailed approximation is used.

### Common mistake

Using a proposal with thin tails. A rare draw then gets a huge weight, the variance becomes infinite, and the estimate is dominated by one sample.
