# Estimators

An estimator is a statistic used to guess a population parameter. It is a random variable because it depends on the sample.

## Definition

A point estimator maps the sample to a value in the parameter space. Its distribution is the sampling distribution.

## Examples

The sample mean estimates a population mean and the sample variance estimates a population variance.

## Quality

An estimator is judged by bias, variance and mean squared error, and no single estimator optimises all three at once.

To check your understanding, map the sample to a value, estimate a mean and measure bias.

An estimator is a rule, and its value is random.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the bias-variance decomposition of MSE)

For an estimator \(\hat\theta\) of \(\theta\),
\[
\operatorname{MSE}(\hat\theta)
=E\left[(\hat\theta-\theta)^{2}\right]
=\operatorname{Var}(\hat\theta)+\operatorname{Bias}(\hat\theta)^{2}.
\]
Consequently an estimator with larger variance can have smaller mean squared error than an unbiased one, when its bias is small.

## Proof

Add and subtract the mean of the estimator:
\[
\hat\theta-\theta
=\left(\hat\theta-E[\hat\theta]\right)
+\left(E[\hat\theta]-\theta\right).
\]
Squaring and taking expectations,
\[
E[(\hat\theta-\theta)^{2}]
=E\left[(\hat\theta-E\hat\theta)^{2}\right]
+2E\left[(\hat\theta-E\hat\theta)(E\hat\theta-\theta)\right]
+(E\hat\theta-\theta)^{2}.
\]
The middle term vanishes because \(E[\hat\theta-E\hat\theta]=0\) and the second factor is constant. The first term is the variance and the last is the squared bias.

## Worked example

Estimator \(A\) is unbiased with variance \(4\). Estimator \(B\) has bias \(1\) and variance \(1\). Compare their mean squared errors.

For \(A\),
\[
\operatorname{MSE}(A)=4+0^{2}=4.
\]
For \(B\),
\[
\operatorname{MSE}(B)=1+1^{2}=2.
\]
So \(B\) has the smaller mean squared error despite being biased.

**Answer.** \(\operatorname{MSE}(B)=2<4=\operatorname{MSE}(A)\), so \(B\) is preferable under squared-error loss.

**Check.** The decomposition gives \(1+1=2\) for \(B\), and \(4+0=4\) for \(A\). A small bias of \(1\) costs one unit of squared error, while the variance saving is three units. The comparison is specific to squared-error loss; absolute-error loss would rank them differently.

### Common mistake

The smallest variance does not automatically give the best estimator. An unbiased estimator with variance \(4\) is worse in mean squared error than a biased estimator with variance \(1\) and bias \(1\). The choice of loss function decides the ranking, and unbiasedness is not a universal requirement.
