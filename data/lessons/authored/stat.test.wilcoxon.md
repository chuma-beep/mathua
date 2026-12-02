# The Wilcoxon signed-rank test

The Wilcoxon signed-rank test compares paired differences without assuming normality.

## Rank the absolute differences

Discard zero differences. Rank the remaining absolute differences from smallest to largest. Tied ranks receive the average rank.

## Sum the signed ranks

Attach the sign of each difference to its rank. Sum the positive ranks and the negative ranks separately. The test statistic is usually the smaller of the two sums.

## Read the test conclusion

Compare the statistic with a table or a normal approximation. A small statistic rejects the null hypothesis of a symmetric median difference. The conclusion is about the median, not the mean.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

Six paired differences are $4, -2, 6, 1, -3, 5$. Their absolute values are $4,2,6,1,3,5$, which receive ranks $4,2,6,1,3,5$ because all are distinct. Attaching the signs gives signed ranks

$$+4,\ -2,\ +6,\ +1,\ -3,\ +5.$$

The positive sum is $W^+ = 4+6+1+5 = 16$ and the negative sum is $W^- = 2+3 = 5$, so the smaller statistic is $W = 5$.

For $n = 6$ there are $2^6 = 64$ equally likely sign patterns under the null. Ten of them give $W^+ \le 5$, so the two-sided exact p-value is $2(10/64) = 0.3125$. The differences are not significant at the $5\%$ level.

## Derivation

Let $D_i$ be the paired difference and $R_i$ the rank of $|D_i|$ among the nonzero absolute differences. The statistic is

$$W^+ = \sum_{i: D_i > 0} R_i.$$

Under the null hypothesis that the differences are symmetric about zero, each sign is independent and equally likely, so $W^+$ is a sum of a random subset of the ranks $1, \dots, n$. Hence

$$E[W^+] = \frac{n(n+1)}{4}, \qquad \operatorname{Var}(W^+) = \frac{n(n+1)(2n+1)}{24}.$$

The exact distribution is obtained by enumerating the $2^n$ sign patterns, which is feasible for small $n$; for larger $n$ the standardised $W^+$ is approximately normal, with a continuity correction of $0.5$.

Zero differences are discarded, which reduces $n$. Ties among absolute values receive average ranks, and the variance needs a correction for them. The test assumes symmetry of the difference distribution, not normality, and it is sensitive to the median of the differences rather than the mean. It is the paired analogue of the Mann-Whitney test and the rank analogue of the paired t test.
