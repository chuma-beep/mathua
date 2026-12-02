# Consistency

An estimator is consistent when it converges in probability to the parameter as the sample grows.

## Definition

Consistency requires that for every positive tolerance, the probability of an error larger than that tolerance tends to zero.

## Sufficient conditions

Vanishing bias and vanishing variance together imply consistency by Chebyshev's inequality.

## Failure

An estimator can be unbiased at every sample size and still fail to converge if its variance does not shrink.

To check your understanding, fix a tolerance, send the bias to zero and keep the estimator unbiased.

Consistency is a large-sample statement about concentration.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (vanishing bias and variance imply consistency)

Let \(\hat\theta_n\) be an estimator with \(E[\hat\theta_n]\to\theta\) and \(\operatorname{Var}(\hat\theta_n)\to0\). Then \(\hat\theta_n\to\theta\) in probability. In particular, an unbiased estimator whose variance tends to zero is consistent.

## Proof

Write the error as
\[
\hat\theta_n-\theta
=\left(\hat\theta_n-E[\hat\theta_n]\right)
+\left(E[\hat\theta_n]-\theta\right).
\]
The mean squared error is
\[
E\left[(\hat\theta_n-\theta)^{2}\right]
=\operatorname{Var}(\hat\theta_n)+\operatorname{Bias}(\hat\theta_n)^{2},
\]
and both terms tend to zero by hypothesis. For every \(\varepsilon>0\), Markov's inequality gives
\[
P\left(|\hat\theta_n-\theta|\ge\varepsilon\right)
\le\frac{E[(\hat\theta_n-\theta)^{2}]}{\varepsilon^{2}}\to0.
\]
That is convergence in probability.

## Worked example

Let \(X_1,\dots,X_n\) be Bernoulli with unknown \(p\), and estimate \(p\) by \(\bar X\). Bound \(P(|\bar X-p|\ge0.1)\) at \(n=100\).

The estimator is unbiased and
\[
\operatorname{Var}(\bar X)=\frac{p(1-p)}{n}\le\frac{1}{4n}=\frac{1}{400}.
\]
Chebyshev's inequality gives
\[
P\left(|\bar X-p|\ge0.1\right)
\le\frac{p(1-p)}{n(0.1)^{2}}
\le\frac{0.25}{100(0.01)}=0.25.
\]

**Answer.** The Chebyshev bound is \(0.25\); the estimator is consistent because the bound tends to zero as \(n\to\infty\).

**Check.** The bound uses \(p(1-p)\le1/4\), with equality at \(p=1/2\). The actual probability at \(p=1/2\) is about \(0.0455\) by the normal approximation, so Chebyshev is valid but loose. The conclusion of consistency needs only the limit, not a sharp constant.

### Common mistake

Unbiasedness at every sample size does not imply consistency. The estimator \(\hat\theta_n=X_1\), which ignores all but the first observation, is unbiased but has variance \(\sigma^{2}\) for every \(n\), so it does not concentrate. Consistency needs the variance, or the mean squared error, to vanish.
