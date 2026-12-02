# Maximum likelihood

The maximum likelihood estimator chooses the parameter that makes the observed sample most probable.

## Definition

The estimator maximises the likelihood, or equivalently the log likelihood, over the parameter space.

## Properties

Under regularity the estimator is consistent and asymptotically normal, with asymptotic variance given by the inverse Fisher information.

## Computation

Setting the score to zero gives the likelihood equations, which are often solvable in closed form for exponential families.

To check your understanding, write the likelihood, use consistency and set the score to zero.

Maximum likelihood turns a model into an estimating equation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (invariance of the maximum likelihood estimator)

Let \(\hat\theta\) maximise the likelihood \(L(\theta;x)\) over \(\Theta\). If \(\varphi=g(\theta)\) is a reparameterisation with \(g\) a bijection from \(\Theta\) onto its image, then the maximum likelihood estimator of \(\varphi\) is \(\hat\varphi=g(\hat\theta)\).

## Proof

For each \(\varphi\) in the image of \(g\), there is exactly one \(\theta=g^{-1}(\varphi)\). The likelihood as a function of \(\varphi\) is
\[
\tilde L(\varphi;x)=L\left(g^{-1}(\varphi);x\right).
\]
Maximising \(\tilde L\) over \(\varphi\) is the same as maximising \(L\) over \(\theta\), because \(g^{-1}\) is a bijection and the two maxima are attained at matched points. If \(\hat\theta\) maximises \(L\), then \(g(\hat\theta)\) maximises \(\tilde L\). The argument does not require \(g\) to be linear or monotone, only one-to-one.

## Worked example

A sample is \(2,4,6,8,10\) from a normal model with unknown mean and variance. Find the maximum likelihood estimates of \(\mu\) and \(\sigma^{2}\).

The log likelihood is maximised by
\[
\hat\mu=\bar x=\frac{2+4+6+8+10}{5}=6.
\]
The variance estimate is the average squared deviation from \(\bar x\):
\[
\hat\sigma^{2}=\frac1n\sum_i(x_i-\bar x)^{2}
=\frac{16+4+0+4+16}{5}=\frac{40}{5}=8.
\]

**Answer.** \(\hat\mu=6\) and \(\hat\sigma^{2}=8\). The unbiased estimate would be \(s^{2}=40/4=10\).

**Check.** The deviations sum to zero: \((-4)+(-2)+0+2+4=0\). The squared deviations sum to \(40\), and dividing by \(n=5\) gives the MLE. The estimate is invariant under the reparameterisation to the standard deviation: \(\hat\sigma=\sqrt8\approx2.828\).

### Common mistake

The maximum likelihood estimator is not always unbiased. Here \(\hat\sigma^{2}\) has expectation \(8\cdot(4/5)=6.4\) if the true variance were \(8\), so it is biased low by a factor \((n-1)/n\). Invariance concerns reparameterisation, not unbiasedness.
