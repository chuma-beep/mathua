# The paired t test

The paired t test compares two measurements taken on the same unit. Each pair produces one difference, and the test asks whether the mean difference is zero.

## Paired observations

Before-and-after measurements are paired. A reading from the same person under two treatments is paired. The pairing removes the variation between units, which often makes the test more sensitive.

The pairs must stay together. Treating paired observations as two independent samples discards the pairing and gives the wrong standard error.

## Difference scores

For each pair, subtract one measurement from the other. If the before value is $b$ and the after value is $a$, use $d = a - b$.

The sample mean of the differences is $\bar{d}$. A positive mean difference means the second measurement tends to be larger. A negative mean difference means the first tends to be larger.

## The paired t statistic

Let $s_d$ be the standard deviation of the differences and $n$ the number of pairs. The test statistic is

$$t = \frac{\bar{d}}{s_d / \sqrt{n}}.$$

The degrees of freedom are $n - 1$. The calculation is the one-sample t test applied to the difference scores.

## Worked example

Eight subjects are measured before and after a treatment, with differences (after minus before)
\[
2,\ -1,\ 5,\ 8,\ -3,\ 4,\ 6,\ 1.
\]
Compute the paired \(t\) statistic and compare it with the 5 percent critical value \(2.365\) for seven degrees of freedom.

1. The mean difference is
\[
\bar{d}=\frac{2-1+5+8-3+4+6+1}{8}=\frac{22}{8}=2.75.
\]
2. The deviations from 2.75 are \(-0.75,-3.75,2.25,5.25,-5.75,1.25,3.25,-1.75\), whose squares sum to \(95.5\).
3. The sample variance is \(95.5/7\approx13.643\), so \(s_d\approx3.694\).
4. The standard error is \(3.694/\sqrt{8}\approx1.306\).
5. The statistic is
\[
t=\frac{2.75}{1.306}\approx2.105.
\]
6. Since \(2.105<2.365\), the null hypothesis of no mean change is not rejected at the 5 percent level.

## Derivation

Pairing turns two measurements on the same unit into one difference, \(d_i=a_i-b_i\). The mean difference estimates \(\mu_a-\mu_b\), and its variance is
\[
\operatorname{Var}(\bar{d})=\frac{\sigma_a^2+\sigma_b^2-2\rho\sigma_a\sigma_b}{n}.
\]
When the two measurements are positively correlated, as before-and-after readings usually are, the covariance term reduces the variance, which is why the paired test is more sensitive than treating the two samples as independent. Under normality of the differences the statistic
\[
t=\frac{\bar{d}}{s_d/\sqrt{n}}
\]
has a \(t\) distribution with \(n-1\) degrees of freedom under the null. The test is exactly the one-sample \(t\) test applied to the difference scores.

### Common mistake

Pairing must be preserved in the analysis. Splitting paired data into two independent samples discards the covariance and inflates the standard error, so a real effect can be missed.
