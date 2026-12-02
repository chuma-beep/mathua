# Stratified sampling

A population can be split into groups whose internal variation is small. Sampling inside each group and combining the group estimates removes the between-group component of the variance.

## The strata

Each stratum is sampled separately and weighted by its share of the population. The combined estimator is unbiased and its variance is the weighted sum of the within-stratum variances.

## Allocation

Samples can be allocated in proportion to stratum size or in proportion to size times standard deviation. The second rule minimises variance for a fixed budget when the strata differ in spread.

## The gain

The reduction equals the between-stratum variance that the unstratified design would have carried. Strong separation between strata therefore gives a large gain, and overlapping strata give almost none.

To check your understanding, sample each stratum, use proportional allocation and remove between-group variance.

Stratification is useful when the data has natural blocks, for example by class or by region, and the block means differ while the within-block spread stays modest.

## Worked example

Estimate a population mean with three strata of sizes \(500\), \(300\) and \(200\), with means \(2\), \(5\), \(8\) and standard deviations \(1\), \(4\), \(2\).

**Step 1. Weights.** The strata are \(0.5\), \(0.3\) and \(0.2\) of the population.

**Step 2. Weighted mean.** \(0.5(2)+0.3(5)+0.2(8)=1+1.5+1.6=4.1\).

**Step 3. Variance.** Proportional allocation gives variance \(\sum w_h^2\sigma_h^2/n_h\), and the middle stratum dominates because its deviation is largest.

**Answer.** The stratified estimate uses the known sizes and falls below the variance of a plain sample when the strata differ.

**Check.** With equal means the strata add nothing and the stratified estimate coincides with the plain one.

## Theorem

Stratified sampling is unbiased and its variance is at most that of simple random sampling, with equality when the stratum means coincide. Neyman allocation, \(n_h\propto w_h\sigma_h\), is optimal for a fixed total sample size.

### Common mistake

Allocating equally across strata regardless of size. Equal allocation over-samples small strata and under-samples the large ones, which raises the variance.
