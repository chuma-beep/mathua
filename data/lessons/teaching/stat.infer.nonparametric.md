# Nonparametric Tests

**Nonparametric test:** A test that does not assume a particular distribution for the population, often working with signs or ranks instead of the raw values. The sign test and the Wilcoxon signed-rank test are the standard paired examples.

## When normality is not available

Small samples, ordinal data and heavy outliers all undermine tests that assume normality. A nonparametric test replaces the distributional assumption with a weaker one, usually only that the observations are independent and come from a continuous distribution under the null.

## Worked: the sign test

1. For paired data, record only whether each difference is positive or negative.
2. Under the null of no effect, each sign is equally likely, so the number of positive signs is binomial with $n$ trials and $p = 1/2$.
3. Compare the observed count with that binomial distribution; an extreme count is evidence against the null.

## Ranks and the cost of fewer assumptions

The Wilcoxon signed-rank test ranks the absolute differences before comparing the positive and negative sums, which recovers some information about magnitude. Suppose eight pairs give differences

$$2,\ -1,\ 5,\ 8,\ -3,\ 4,\ 6,\ -2.$$

Their absolute values are 2, 1, 5, 8, 3, 4, 6 and 2. Sorting those absolute values from smallest to largest gives 1, 2, 2, 3, 4, 5, 6 and 8, with ranks 1 through 8; the two tied values of size 2 share ranks 2 and 3, so each receives the average rank 2.5. Assigning those ranks back to the original order gives 2.5, 1, 6, 8, 4, 5, 7 and 2.5. The five positive differences (2, 5, 8, 4 and 6) contribute

$$2.5 + 6 + 8 + 5 + 7 = 28.5,$$

and the three negative differences (-1, -3 and -2) contribute

$$1 + 4 + 2.5 = 7.5.$$

The test compares these two sums. A large imbalance is evidence that the median difference is not zero, while a small imbalance is consistent with no effect.

Dropping the magnitudes costs power when the parametric assumptions actually hold. The signed-rank test also assumes the differences are symmetric about their median, and ties need a correction. Choose the nonparametric route when the assumptions are doubtful, not merely because it sounds safer. With clearly normal paired data and no serious outliers, the paired $t$ test is usually the better choice.

## Worked example

Ten pairs of measurements give 8 positive differences and 2 negative ones. Carry out a two-sided sign test at the 5 percent level and state whether the result is significant.

1. Under the null hypothesis each difference is equally likely to be positive or negative, so the number of positive signs is binomial with \(n=10\) and \(p=1/2\).
2. The observed count is 8. The two-sided p-value is
\[
2\sum_{k=8}^{10}\binom{10}{k}\left(\frac12\right)^{10}
=2\cdot\frac{45+10+1}{1024}
=\frac{112}{1024}\approx0.109.
\]
3. Since \(0.109>0.05\), the null hypothesis is not rejected.
4. Eight of ten is suggestive but not unusual enough to rule out chance at this sample size.

## Derivation

The sign test discards magnitudes and keeps only the direction of each difference. Under the null of no effect the signs are independent Bernoulli variables with probability \(1/2\), so the count of positive signs has a binomial distribution with parameters \(n\) and \(1/2\) whatever the underlying distribution of the differences, provided it is continuous and centred at zero. That distribution-free property is what makes the test exact at any sample size. The Wilcoxon signed-rank test keeps more information by ranking the absolute differences and comparing the sum of the positive ranks with the sum of the negative ranks. Under the null each assignment of signs to ranks is equally likely, so the null distribution can be enumerated, and the test is much more powerful than the sign test when the differences are roughly symmetric, though it still assumes symmetry for a pure location test.

### Common mistake

The sign test ignores magnitude, so it has little power when the effects are consistent but small. It also assumes the pairs are independent; repeated measurements on the same subject are not independent pairs.
