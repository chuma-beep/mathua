# The One-Sample z Statistic

**z statistic:** $z = (\bar{x} - \mu_0)/(\sigma/\sqrt{n})$ measures how many standard errors the sample mean lies from the null mean $\mu_0$. It is used when the population standard deviation $\sigma$ is known and the sampling distribution is approximately normal.

## A signal measured in standard errors

The denominator is the standard error of the mean: the typical distance between a sample mean and the population mean for samples of size $n$. Dividing by it puts the gap on a universal scale. A z of 1 means the sample mean is one standard error above the null value; a z of 2.5 is much stronger evidence.

## Worked: computing z

1. A sample of 16 has mean 48, and the null mean is 50 with $\sigma = 4$.
2. The standard error is $4/\sqrt{16} = 1$.
3. So $z = (48 - 50)/1 = -2$: the sample mean is two standard errors below the null value.

## When the z statistic applies

The z version needs the population standard deviation, which is rarely known in practice. It also relies on the sampling distribution of the mean being normal, which the central limit theorem supplies for large samples even when the population is not normal. When $\sigma$ is estimated from the data, the t statistic replaces z.

## Derivation

Let $X_1, \dots, X_n$ be independent with mean $\mu$ and known variance $\sigma^2$. Under $H_0: \mu = \mu_0$ the sample mean has mean $\mu_0$ and variance $\sigma^2/n$, so

$$Z = \frac{\bar{X} - \mu_0}{\sigma/\sqrt{n}}$$

has mean $0$ and variance $1$. If the data are normal, $Z$ is exactly standard normal. If they are not, the central limit theorem makes $Z$ approximately standard normal for large $n$, which is the usual justification for the test in large samples.

A two-sided test rejects when $|Z| > z_{1-\alpha/2}$, and its p-value is

$$p = 2\left(1 - \Phi(|z|)\right).$$

For the one-sided alternative $\mu > \mu_0$ the rejection region is $Z > z_{1-\alpha}$ and $p = 1 - \Phi(z)$. The test is the same construction as the t test with $\sigma$ known; replacing $\sigma$ by $s$ and using the t reference distribution accounts for the extra uncertainty in the estimate.
