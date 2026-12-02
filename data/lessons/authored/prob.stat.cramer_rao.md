# The Cramer-Rao bound

The Cramer-Rao bound limits the variance of an unbiased estimator by the reciprocal of the Fisher information.

## Statement

For an unbiased estimator, the variance is at least one over the Fisher information of the sample.

## Fisher information

Information is the expected squared score, the derivative of the log likelihood with respect to the parameter.

## Equality

Equality holds when the score is proportional to the estimation error, which happens for exponential families in natural parameters.

To check your understanding, assume unbiasedness, differentiate the log likelihood and relate score to error.

Information sets a floor on the variance of unbiased estimators.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Cramer-Rao lower bound)

Let \(X_1,\dots,X_n\) be independent with density \(f(x;\theta)\), and suppose the model is regular: the support does not depend on \(\theta\) and differentiation under the integral is allowed. Let
\[
I_n(\theta)=E\left[\left(\frac{\partial}{\partial\theta}\log L(\theta;X)\right)^{2}\right]
\]
be the Fisher information. For any unbiased estimator \(\hat\theta\),
\[
\operatorname{Var}(\hat\theta)\ge\frac{1}{I_n(\theta)}.
\]
For independent observations \(I_n(\theta)=nI_1(\theta)\).

## Proof

Let \(U=\frac{\partial}{\partial\theta}\log L(\theta;X)\) be the score. Regularity gives \(E[U]=0\), because differentiating \(\int L\,dx=1\) gives \(\int\frac{\partial L}{\partial\theta}dx=E[U]=0\). Hence \(\operatorname{Var}(U)=E[U^{2}]=I_n(\theta)\).

Unbiasedness gives \(\int\hat\theta(x)L(\theta;x)\,dx=\theta\). Differentiating both sides,
\[
1=\int\hat\theta(x)\frac{\partial L}{\partial\theta}\,dx
=E\left[\hat\theta\,U\right]
=\operatorname{Cov}(\hat\theta,U),
\]
since \(E[U]=0\). The Cauchy-Schwarz inequality then gives
\[
1=\operatorname{Cov}(\hat\theta,U)^{2}
\le\operatorname{Var}(\hat\theta)\operatorname{Var}(U)
=\operatorname{Var}(\hat\theta)I_n(\theta).
\]
Rearranging yields the bound. For independent observations the log likelihood is a sum, so the score variances add and \(I_n=nI_1\).

## Worked example

For a Bernoulli sample of size \(n=50\) with \(p=0.3\), compute the Cramer-Rao bound for unbiased estimators of \(p\) and compare it with the variance of \(\bar X\).

The log likelihood is
\[
\ell(p)=S\log p+(n-S)\log(1-p),
\]
with score
\[
U=\frac{S}{p}-\frac{n-S}{1-p}.
\]
Its variance is \(n/(p(1-p))\), so
\[
I_1(p)=\frac{1}{p(1-p)},\qquad
I_{50}(p)=\frac{50}{0.21}\approx238.10.
\]
The bound is
\[
\operatorname{Var}(\hat p)\ge\frac{1}{238.10}\approx0.0042.
\]
The estimator \(\bar X\) has variance \(p(1-p)/n=0.21/50=0.0042\), so it attains the bound.

**Answer.** The bound is \(0.0042\) (standard deviation \(0.0648\)), and \(\bar X\) attains it.

**Check.** The bound can be written \(p(1-p)/n\), which equals \(0.3(0.7)/50=0.0042\). Equality in Cauchy-Schwarz requires the score to be proportional to \(\hat\theta-\theta\), and for a Bernoulli sample \(U=(S-np)/(p(1-p))\) is proportional to \(\bar X-p\).

### Common mistake

The bound applies to unbiased estimators under regularity. A biased estimator can have variance below the bound, and the constant estimator \(\hat\theta=0\) has zero variance. The bound is a statement about unbiased estimation, not a universal floor.
