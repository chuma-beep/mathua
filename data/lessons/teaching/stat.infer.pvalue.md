# p-values and Significance

**p-value:** The probability, computed under the null hypothesis, of observing a test statistic at least as extreme as the one obtained. It measures compatibility with the null; it is not the probability that the null is true.

## The probability of data this extreme

A small p-value says that data like ours would be unusual if the null held. A two-sided test counts both tails, a one-sided test counts only the direction of the alternative. The p-value is a summary of the evidence, not a decision: the decision comes from comparing it with the significance level fixed in advance.

## Worked: comparing p with alpha

1. A test gives p = 0.03 and alpha is 0.05.
2. Since 0.03 < 0.05, the result is statistically significant and the null is rejected.
3. With p = 0.20 the same test would fail to reject, because the data are not unusual enough under the null.

## What a p-value does not say

It does not give the probability that the null is true, the size of the effect, or the probability that a replication will succeed. A tiny effect in a huge sample can produce a tiny p-value, and a large effect in a small sample can produce a large one. Report the effect size and interval alongside the p-value.

## Worked example

A one-sided test of \(H_0:\mu=0\) against \(H_1:\mu>0\) gives \(z=1.8\). Find the p-value using \(\Phi(1.8)=0.9641\), and state the decision at the 1 percent and 5 percent levels.

1. The alternative is one-sided in the upper direction, so the p-value is the upper tail:
\[
p=1-\Phi(1.8)=1-0.9641=0.0359.
\]
2. At the 5 percent level \(0.0359<0.05\), so the null is rejected.
3. At the 1 percent level \(0.0359>0.01\), so the null is not rejected.
4. The same data can be significant at one level and not at another; the level must be fixed before the test.

## Derivation

For a test statistic \(T\) and an observed value \(t\), the p-value is
\[
p=\sup_{\theta\in H_0}P_\theta\bigl(T\ge t\bigr)
\]
for an upper-tailed test, with the inequality reversed for a lower tail and both tails summed for a two-sided alternative. If \(T\) is continuous and the null is simple, the probability integral transform makes the p-value uniformly distributed on \([0,1]\) under the null, because \(P(p\le u)=P(T\ge t_u)=u\). That uniformity is what makes the rule "reject when \(p<\alpha\)" have Type I error rate exactly \(\alpha\). For discrete statistics the p-value is stochastically larger than uniform, so the test is conservative.

### Common mistake

The p-value is not the probability that the null is true, and \(1-p\) is not the probability that the alternative is true. It is a tail probability computed under the null, and it says nothing about effect size or about the prior plausibility of the hypothesis.
