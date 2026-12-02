# The One-Sample t Statistic

**t statistic:** $t = (\bar{x} - \mu_0)/(s/\sqrt{n})$ replaces the unknown population standard deviation with the sample standard deviation $s$. The reference distribution is Student's t with $n - 1$ degrees of freedom, which has heavier tails than the normal.

## Replacing sigma with s

Using $s$ adds variability, because $s$ is itself estimated from the same sample. The t distribution accounts for that extra uncertainty: it is wider than the normal, especially for small samples, so the same t value is less surprising than the same z value.

## Worked: computing t

1. A sample of 9 has mean 54, null mean 50 and sample standard deviation 6.
2. The standard error is $6/\sqrt{9} = 2$.
3. So $t = (54 - 50)/2 = 2$, to be compared with a t distribution on 8 degrees of freedom.

## Degrees of freedom and heavier tails

The degrees of freedom are $n - 1$, one less than the sample size because the deviations are measured from the estimated mean. As $n$ grows the t distribution approaches the normal, so the distinction matters most for small samples. A t test is the standard one-sample test whenever $\sigma$ is unknown.

## Derivation

Let $X_1, \dots, X_n$ be independent $N(\mu, \sigma^2)$ observations, and test $H_0: \mu = \mu_0$. Define

$$Z = \frac{\bar{X} - \mu_0}{\sigma/\sqrt{n}}, \qquad V = \frac{(n - 1)s^2}{\sigma^2}.$$

Under the null hypothesis $Z$ is standard normal. The sample variance satisfies $V \sim \chi^2_{n-1}$, and by Cochran's theorem $Z$ and $V$ are independent. The t statistic is the ratio

$$T = \frac{Z}{\sqrt{V/(n - 1)}} = \frac{\bar{X} - \mu_0}{s/\sqrt{n}}.$$

A standard normal divided by the square root of an independent chi-square over its degrees of freedom has a t distribution, so $T \sim t_{n-1}$. Its density is

$$f(t) = \frac{\Gamma(n/2)}{\sqrt{(n-1)\pi}\,\Gamma((n-1)/2)} \left(1 + \frac{t^2}{n-1}\right)^{-n/2}.$$

The heavy tails come from the random denominator: a small $s$ inflates the ratio. The variance of the distribution is $df/(df - 2)$ for $df > 2$, which exceeds $1$ and approaches $1$ as $n$ grows. This is why the same numerical value is less surprising under t than under the normal, and why the difference matters most for small samples.
