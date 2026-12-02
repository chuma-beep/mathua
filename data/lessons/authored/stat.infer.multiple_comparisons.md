# Multiple comparisons and false discovery rate

Multiple testing raises the chance of a false positive when many hypotheses are tested at once. Bonferroni controls the family-wise error rate, and Benjamini-Hochberg controls the false discovery rate.

## Bonferroni correction

Bonferroni divides the target error rate by the number of tests. A p-value is rejected when it is at most alpha divided by m. The rule is simple and controls the family-wise error rate without assumptions about dependence.

## Family-wise error

The family-wise error rate is the probability of at least one false rejection. The Bonferroni bound is alpha times m before correction. It is conservative when many tests are correlated.

## Benjamini-Hochberg

Order the p-values from smallest to largest. Compare the i-th p-value with i times alpha divided by m and take the largest i that passes. This step-up rule controls the false discovery rate under independence or positive dependence.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Worked example

Six hypotheses are tested and the ordered p-values are
\[
0.001,\ 0.004,\ 0.008,\ 0.020,\ 0.030,\ 0.900.
\]
Apply the Bonferroni rule and the Benjamini-Hochberg step-up at a target rate of 0.05 and compare the rejections.

1. Bonferroni divides 0.05 by 6, giving a threshold of \(0.00833\). The p-values at most that threshold are 0.001, 0.004 and 0.008, so three hypotheses are rejected.
2. For Benjamini-Hochberg the thresholds \(i(0.05)/6\) are
\[
0.0083,\ 0.0167,\ 0.0250,\ 0.0333,\ 0.0417,\ 0.0500.
\]
3. The largest position at which the p-value is at most its threshold is \(i=5\), since \(0.030\le0.0417\), while \(0.900>0.05\).
4. The step-up rule rejects positions 1 to 5, so five hypotheses are rejected.
5. The extra rejections cost a controlled false discovery rate rather than a controlled family-wise error rate.

## Derivation

Bonferroni controls the family-wise error rate, the probability of at least one false rejection. If each of \(m\) true nulls is rejected with probability at most \(\alpha/m\), the union bound gives
\[
P(\text{any false rejection})\le\sum_{i=1}^{m}P(\text{reject true }H_i)\le m\cdot\frac{\alpha}{m}=\alpha,
\]
with no assumption about dependence. Benjamini-Hochberg controls the false discovery rate, the expected proportion of false discoveries among the rejected hypotheses. Ordering the p-values and rejecting up to the largest \(i\) with \(p_{(i)}\le i\alpha/m\) keeps the expected false discovery proportion at most \(\alpha\) under independence or positive dependence. The step-up structure is what buys power: a single small p-value raises the threshold for every hypothesis below it, whereas Bonferroni applies the same strict threshold to all.

### Common mistake

A Bonferroni-adjusted p-value is not the probability that a particular rejection is false. It is a bound on the chance of any false rejection in the family, and it is conservative when the tests are correlated.
