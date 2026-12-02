# The standard error

## The precision of an estimate

The standard error is the standard deviation of the sample mean, and it measures how precisely the mean has been estimated rather than how spread out the data is. A second sample would give a different mean, and the standard error is the typical size of that difference.

It is the number that appears in every confidence interval and test statistic about a mean, which is why it is worth separating from the standard deviation it is computed from.

## The square root of the sample size

The standard error is the sample's standard deviation divided by the square root of the sample size. The division is by the square root rather than the count, so quadrupling the sample halves the error: precision improves with more data, but slowly.

That slow improvement is why a study that wants to double its precision needs four times the data, and why very large samples are expensive for small gains.

## Comparing with the standard deviation

The standard deviation describes one observation and does not change as the sample grows, since it is a property of the data. The standard error describes the estimate of the mean and shrinks as the sample grows.

Confusing the two is the most common error in reading a reported result, and the units are the same, so the mistake is invisible without the distinction.

## Worked example

A sample of $n = 36$ has standard deviation $s = 12$. The standard error of the mean is

$$SE = \frac{12}{\sqrt{36}} = 2.$$

A rough $95\%$ interval is the estimate plus or minus about two standard errors, so a mean of $50$ gives $(46, 54)$.

If the sample were four times larger, $n = 144$, the standard error would halve to $12/12 = 1$ and the interval would narrow to about $(48, 52)$. Quadrupling the sample is what doubling the precision costs.

The same data have a standard deviation of $12$ regardless of the sample size. The standard deviation describes one observation; the standard error describes the estimate.

## Derivation

For independent observations with variance $\sigma^2$, the sample mean has

$$\operatorname{Var}(\bar{X}) = \frac{\sigma^2}{n}, \qquad SE(\bar{X}) = \frac{\sigma}{\sqrt{n}}.$$

The square root is what makes precision improve slowly: the standard error is proportional to $1/\sqrt{n}$, so a hundredfold reduction in error needs ten thousand times the data.

When $\sigma$ is unknown it is replaced by $s$, and the ratio $(\bar{X} - \mu)/(s/\sqrt{n})$ follows a t distribution rather than a normal one. For a proportion, the analogous result is $SE(\hat{p}) = \sqrt{\hat{p}(1-\hat{p})/n}$, obtained from the variance of a Bernoulli variable. For a nonlinear transformation of an estimate, the delta method gives $SE(g(\hat{\theta})) \approx |g'(\hat{\theta})|\,SE(\hat{\theta})$.

With sampling without replacement from a finite population, the variance is multiplied by $(N-n)/(N-1)$, which is close to one when the population is much larger than the sample. The bootstrap estimates the standard error by resampling when no formula is available, at the cost of relying on the sample as a stand-in for the population.
