# Skewness and distribution shape

Skewness describes an asymmetry in a distribution. A right-skewed distribution has a longer right tail, while a left-skewed distribution has a longer left tail.

## Symmetry and tails

A symmetric distribution has tails of similar length. A right-skewed distribution has a few unusually large values that stretch the right tail. Income and house prices are often right-skewed.

A left-skewed distribution has a longer left tail. Exam scores with a ceiling effect can look left-skewed because many scores cluster near the top.

## Mean and median under skew

In a right-skewed distribution the mean is usually larger than the median, because extreme large values pull the mean upward. In a left-skewed distribution the mean is usually smaller than the median.

The direction of the pull is a useful check, not a proof. Compare the mean and median together with a graph instead of relying on one summary.

## Reading shape from a graph

A histogram shows the tails, the centre and the number of peaks. Two separated peaks mean the data may mix two groups, and a single summary can hide that structure.

Skewness is a property of the whole distribution. A mean, median or standard deviation alone cannot tell you the shape.

## Worked example

The sample \(1, 2, 2, 3, 9\) is right-skewed. Compute its mean, median and moment skewness, and check that the sign of the skewness agrees with the position of the mean relative to the median.

1. The mean is \(17/5=3.4\) and the median is 2, so the mean lies to the right, as expected for a right tail.
2. The deviations from the mean are \(-2.4,-1.4,-1.4,-0.4,5.6\).
3. Their squares sum to \(41.2\), so the variance is \(41.2/5=8.24\) and the standard deviation is about \(2.871\).
4. Their cubes sum to \(156.24\), so the third moment is \(31.248\).
5. The moment skewness is
\[
\frac{31.248}{2.871^3}\approx\frac{31.248}{23.66}\approx1.32,
\]
positive, matching the right tail.

## Derivation

Moment skewness standardises the third central moment by the cube of the standard deviation:
\[
\gamma_1=\frac{E[(X-\mu)^3]}{\sigma^3}.
\]
Dividing by \(\sigma^3\) makes it unitless and invariant under changes of scale and origin, so two variables measured in different units can be compared. A positive value means the cubed positive deviations dominate, which happens when a long right tail carries a few large values; a negative value means the left tail dominates. For a symmetric distribution the third central moment is zero, so \(\gamma_1=0\), though the converse fails: a distribution can have zero third moment and still be asymmetric. The mean-median comparison is a rough check rather than a proof, because it depends on the shape beyond the third moment.

### Common mistake

Skewness is not the same as the presence of outliers. A few extreme values can produce a large skewness in a small sample, and trimming or transforming the data changes the statistic. Report the measure used and the sample size, because the sample skewness is itself a noisy estimate.
