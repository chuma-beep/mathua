# The two-sample t test

The two-sample t test compares the means of two independent groups. It asks whether the observed difference is larger than the difference expected from sampling variation alone.

## Two independent samples

The null hypothesis says the two population means are equal. The alternative says they differ, or says one is larger than the other.

Independence matters. A measurement in the first group must not be paired with a measurement in the second group. Paired observations need the paired t test instead.

## The standard error of the difference

Each sample mean has its own standard error. For sample standard deviations $s_1$ and $s_2$ with sample sizes $n_1$ and $n_2$, the standard error of the difference is

$$SE = \sqrt{\frac{s_1^2}{n_1} + \frac{s_2^2}{n_2}}.$$

The variances add because the two samples are independent. Larger samples make the standard error smaller.

## The two-sample t statistic

The test statistic is

$$t = \frac{\bar{x}_1 - \bar{x}_2}{SE}.$$

The pooled degrees of freedom for the equal-variance form are $n_1 + n_2 - 2$. A large absolute t statistic is evidence against the null hypothesis.

## Worked example

Two independent groups of six give $\bar{x}_1 = 12.5$ with $s_1 = 2.1$ and $\bar{x}_2 = 10.0$ with $s_2 = 1.8$. The observed difference is $2.5$.

The pooled variance is

$$s_p^2 = \frac{5(2.1)^2 + 5(1.8)^2}{6 + 6 - 2} = \frac{22.05 + 16.20}{10} = 3.825.$$

The standard error of the difference is

$$SE = \sqrt{s_p^2\left(\frac{1}{6} + \frac{1}{6}\right)} = \sqrt{\frac{3.825}{3}} = 1.129.$$

So $t = 2.5/1.129 = 2.214$ on $10$ degrees of freedom. The two-sided $5\%$ critical value is $2.228$, so the test does not quite reject at that level; the p-value is about $0.051$. A difference this large is borderline, which is a useful reminder that a fixed threshold turns a smooth p-value into a yes or no answer.

## Derivation

With independent samples from $N(\mu_1, \sigma^2)$ and $N(\mu_2, \sigma^2)$, the difference of means is normal with

$$E[\bar{X}_1 - \bar{X}_2] = \mu_1 - \mu_2, \qquad \operatorname{Var}(\bar{X}_1 - \bar{X}_2) = \sigma^2\left(\frac{1}{n_1} + \frac{1}{n_2}\right).$$

The pooled variance

$$s_p^2 = \frac{(n_1 - 1)s_1^2 + (n_2 - 1)s_2^2}{n_1 + n_2 - 2}$$

is a weighted average of the two unbiased sample variances, so it is unbiased for the common $\sigma^2$. The quantity $(n_1 + n_2 - 2)s_p^2/\sigma^2$ has a chi-square distribution with $n_1 + n_2 - 2$ degrees of freedom and is independent of the difference of means. Forming the ratio of a standard normal to the square root of that chi-square over its degrees of freedom gives

$$t = \frac{(\bar{X}_1 - \bar{X}_2) - (\mu_1 - \mu_2)}{s_p\sqrt{1/n_1 + 1/n_2}} \sim t_{n_1 + n_2 - 2}.$$

The equal-variance form is exact only when the two population variances are equal. When they are not, the Welch statistic keeps the same numerator but uses $s_1^2/n_1 + s_2^2/n_2$ in the denominator, with degrees of freedom from the Welch-Satterthwaite approximation. The Welch form is the safer default in practice.
