# Bias of an estimator

The bias of an estimator is the difference between its expected value and the true parameter. An unbiased estimator is correct on average.

## Definition

Bias is \(E[\hat\theta]-\theta\). It can be positive, negative or zero.

## Sample variance

Dividing by \(n-1\) instead of \(n\) removes the bias caused by using the sample mean.

## Trade-off

A small bias can be worth a large reduction in variance, which is why biased estimators are sometimes preferred.

To check your understanding, take the expectation, compute the plug-in variance and compare bias.

Bias measures average error, not error on one sample.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the bias of the plug-in variance)

Let \(X_1,\dots,X_n\) be independent with mean \(\mu\) and variance \(\sigma^{2}<\infty\), and let
\[
\hat\sigma^{2}=\frac1n\sum_{i=1}^{n}(X_i-\bar X)^{2}.
\]
Then
\[
E[\hat\sigma^{2}]=\frac{n-1}{n}\sigma^{2},
\qquad
\operatorname{Bias}(\hat\sigma^{2})=-\frac{\sigma^{2}}{n},
\]
while \(S^{2}=\frac{1}{n-1}\sum_i(X_i-\bar X)^{2}\) is unbiased.

## Proof

Expand around the true mean:
\[
\sum_{i=1}^{n}(X_i-\bar X)^{2}
=\sum_{i=1}^{n}(X_i-\mu)^{2}-n(\bar X-\mu)^{2}.
\]
The first term has expectation \(n\sigma^{2}\), because each squared deviation has variance \(\sigma^{2}\). The second term has expectation \(n\operatorname{Var}(\bar X)=n(\sigma^{2}/n)=\sigma^{2}\). Therefore
\[
E\left[\sum_i(X_i-\bar X)^{2}\right]=n\sigma^{2}-\sigma^{2}=(n-1)\sigma^{2}.
\]
Dividing by \(n\) gives the bias \(-\sigma^{2}/n\), and dividing by \(n-1\) gives an unbiased estimator.

## Worked example

A sample of size \(n=10\) is drawn from a population with variance \(\sigma^{2}=4\). Compare the plug-in variance and the unbiased sample variance in expectation.

The plug-in estimator has
\[
E[\hat\sigma^{2}]=\frac{9}{10}(4)=3.6,
\]
so its bias is
\[
3.6-4=-0.4=-\frac{4}{10}.
\]
The unbiased estimator has \(E[S^{2}]=4\).

**Answer.** \(E[\hat\sigma^{2}]=3.6\) with bias \(-0.4\); \(S^{2}\) is unbiased with expectation \(4\).

**Check.** The bias is \(-\sigma^{2}/n=-4/10=-0.4\), and \(E[\hat\sigma^{2}]=\sigma^{2}(n-1)/n=4(0.9)=3.6\). As \(n\) grows the bias vanishes, so the plug-in estimator is asymptotically unbiased.

### Common mistake

The plug-in variance is not unbiased even though each \(X_i\) is unbiased for \(\mu\). The deviations are taken from \(\bar X\), which is fitted to the same data, so the sum of squares loses one degree of freedom. Dividing by \(n-1\) restores the expectation.
