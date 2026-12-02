# The one-proportion z test

The one-proportion z test compares a sample proportion with a claimed population proportion. It is the proportion analogue of the one-sample z test for a mean.

## A single population proportion

The null hypothesis names a value $p_0$. The sample proportion is

$$\hat{p} = \frac{x}{n},$$

where $x$ is the number of successes and $n$ is the sample size. For a two-sided test the alternative says $p \ne p_0$.

## Standard error under the null

The standard error uses the null proportion, not the sample proportion:

$$SE = \sqrt{\frac{p_0(1-p_0)}{n}}.$$

Using the null value keeps the test honest: the hypothesised model determines the variability expected under that model.

## The one-proportion z statistic

The test statistic is

$$z = \frac{\hat{p} - p_0}{SE}.$$

The normal approximation is reasonable when $n p_0$ and $n(1-p_0)$ are both at least about 10. Otherwise an exact binomial test is safer.

## Reading the result

A large positive $z$ means the sample proportion sits far above the claimed value in the direction the null model measures. A large negative $z$ means it sits far below. The p-value turns that distance into a probability by asking how often a $z$ at least that extreme would appear if $p_0$ were true.

The test assumes independent observations and a sample that is small relative to the population. A survey that samples the same household twice, or that draws from a list with duplicate entries, breaks independence and makes the standard error too small, so the test overstates its evidence. Report the sample proportion, the null value, the standard error and the p-value together, because the statistic alone does not say how large the difference is in practical terms.

## Worked example

A sample of 200 voters contains 116 in favour of a measure. Test \(H_0:p=0.5\) against a two-sided alternative at the 5 percent level, using \(\Phi(2.26)\approx0.9881\).

1. The sample proportion is \(\hat{p}=116/200=0.58\).
2. Under the null the standard error is
\[
SE=\sqrt{\frac{0.5\cdot0.5}{200}}=\sqrt{0.00125}\approx0.03536.
\]
3. The statistic is
\[
z=\frac{0.58-0.5}{0.03536}\approx2.263.
\]
4. The two-sided p-value is
\[
2\bigl(1-\Phi(2.263)\bigr)\approx2(1-0.9881)=0.0238.
\]
5. Since \(0.0238<0.05\), the null hypothesis is rejected.

## Derivation

The test standardises the sample proportion by its standard error computed under the null hypothesis:
\[
z=\frac{\hat{p}-p_0}{\sqrt{p_0(1-p_0)/n}}.
\]
Under \(H_0\) the numerator has mean zero, and the central limit theorem makes the ratio approximately standard normal when \(np_0\) and \(n(1-p_0)\) are large. Using the null value in the denominator, rather than the sample value, is what makes the statistic have a known distribution under the hypothesis being tested: the sample value would introduce extra variability that the null distribution does not account for. Squaring the statistic gives the score statistic, which is approximately chi-square with one degree of freedom and agrees with the two-sided normal test.

### Common mistake

The test is not the same as checking whether a confidence interval contains \(p_0\) when the interval uses the sample standard error. The two agree closely in large samples but can differ in small ones because they use different denominators.
