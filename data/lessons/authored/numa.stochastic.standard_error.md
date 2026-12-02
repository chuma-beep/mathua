# Monte Carlo standard error

The standard error of a Monte Carlo average falls as the square root of the sample count. Four times the samples halve the error, whatever the dimension.

## The formula

For independent samples with variance \(\sigma^{2}\), the average has standard error \(\sigma/\sqrt{n}\). The estimate is unbiased.

## Rate

To gain one decimal digit of accuracy requires one hundred times as many samples. The rate does not degrade with dimension, which is the method's advantage.

## Estimation

The sample variance replaces the unknown \(\sigma^{2}\). The result is itself noisy, so confidence intervals use a t quantile for small n.

To check your understanding, divide by the root count, quadruple the samples and plug in the sample variance.

The square-root rate is both the guarantee and the limitation of Monte Carlo.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the standard error falls like the square root of the sample size)

For independent samples with variance $\sigma^2$, the mean has standard error $\sigma/\sqrt N$; an estimate of this quantity from the sample is $s/\sqrt N$, and the relative precision of that estimate is about $1/\sqrt{2N}$.

## Proof

The sample mean is a sum of independent terms divided by $N$, so its variance is $\sigma^2/N$ by additivity of variances for independent variables. The sample standard deviation $s$ concentrates around $\sigma$ with relative fluctuation of order $1/\sqrt{2N}$ by the delta method applied to the chi-square distribution of the sum of squares.

## Worked example

**Step 1.** Estimate a proportion with $p=0.5$ and $N=1000$.
**Step 2.** $\sigma=\sqrt{0.25}=0.5$, so the standard error is $0.5/\sqrt{1000}=0.0158$.
**Step 3.** A $95\%$ interval is $\pm1.96\cdot0.0158=\pm0.031$.

**Answer.** standard error $0.0158$, half-width $0.031$.

**Check.** Quadrupling to $N=4000$ halves the standard error to $0.0079$, as the square root law requires.

### Common mistake

quoting the standard deviation instead of the standard error; the former describes the spread of one observation, the latter the precision of the mean.
