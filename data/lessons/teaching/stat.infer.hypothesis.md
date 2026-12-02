# Hypothesis Tests

**Hypothesis test:** A procedure that starts with a null hypothesis $H_0$ (a default value or no effect) and an alternative $H_1$, then asks whether the data are compatible with $H_0$. The significance level $\alpha$ is fixed before the data arrive and caps the chance of rejecting a true null.

## Two claims, one decision

The null is the baseline that the test tries to discredit; the alternative is what replaces it if the evidence is strong enough. A one-sided alternative puts the whole rejection region in one tail, while a two-sided alternative splits it between both. The choice belongs to the question, not to the data.

## Worked: writing the hypotheses

1. A factory claims bags weigh 500 grams. A sample average far below 500 is the concern.
2. The null is $\mu = 500$; the alternative is $\mu < 500$, a one-sided test.
3. If either overfilling or underfilling mattered, the alternative would be $\mu \ne 500$ and the test two-sided.

## Significance is a rule fixed in advance

Alpha is the maximum false-alarm rate the analyst is willing to accept, commonly 0.05. Fixing it before looking at the data prevents moving the goalposts after the result. The test then rejects $H_0$ exactly when the p-value falls below alpha, and "fail to reject" never means that $H_0$ has been proved.

## Worked example

A null hypothesis states that a mean is 50 against a two-sided alternative. A sample gives a test statistic of \(z=2.1\). Find the p-value using \(\Phi(2.1)=0.9821\), and state the decision at the 5 percent level.

1. The alternative is two-sided, so values at least as extreme lie in both tails.
2. The upper tail probability is \(1-0.9821=0.0179\).
3. By symmetry the p-value is \(2(0.0179)=0.0358\).
4. Since \(0.0358<0.05\), the null hypothesis is rejected at the 5 percent level.
5. The result says the data are unusual under the null, not that the null is false with probability 0.964.

## Derivation

A hypothesis test partitions the sample space into a rejection region \(R\) and its complement. The size of the test is the probability of rejecting a true null,
\[
\alpha=P(\text{reject}\mid H_0),
\]
and the p-value is the smallest size at which the observed statistic would be rejected, equivalently the probability under the null of a result at least as extreme as the one observed. For a continuous statistic with a simple null, the p-value is uniformly distributed on \([0,1]\) when the null is true, so rejecting when \(p<\alpha\) has Type I error rate exactly \(\alpha\). The Neyman-Pearson lemma shows that the most powerful test of a simple null against a simple alternative rejects for large values of the likelihood ratio, which is the origin of most standard test statistics. A test controls only the Type I error; its power depends on the effect size, the sample size and the variability.

### Common mistake

The p-value is not the probability that the null hypothesis is true. It is computed assuming the null is true, so it cannot assign a probability to the null without a prior. Nor is \(1-p\) the probability that the alternative is true.
