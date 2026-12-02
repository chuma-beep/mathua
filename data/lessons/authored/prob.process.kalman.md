# The Kalman filter

The Kalman filter belongs to probability_theory.processes. This lesson separates the idea into three question families: predict step, update gain and posterior mean. Each section names the object, shows the computation and states how to check the result.

## Predict step

The first family asks for predict step. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Update gain

The second family asks for update gain. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Posterior mean

The third family asks for posterior mean. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the kalman filter, not just memorised a formula.

## Theorem (the linear Gaussian update)

Let \(x\sim N(\mu,\Sigma)\) and let \(y=Hx+v\) with \(v\sim N(0,R)\) independent of \(x\). Then \(x\mid y\) is normal with
\[
\Sigma^{\prime}=\left(\Sigma^{-1}+H^{T}R^{-1}H\right)^{-1},
\qquad
\mu^{\prime}=\Sigma^{\prime}\left(\Sigma^{-1}\mu+H^{T}R^{-1}y\right).
\]
Equivalently, with gain \(K=\Sigma H^{T}(H\Sigma H^{T}+R)^{-1}\),
\[
\mu^{\prime}=\mu+K(y-H\mu),\qquad
\Sigma^{\prime}=(I-KH)\Sigma.
\]

## Proof

Bayes' rule gives a posterior density proportional to
\[
\exp\left(-\tfrac12(x-\mu)^{T}\Sigma^{-1}(x-\mu)-\tfrac12(y-Hx)^{T}R^{-1}(y-Hx)\right).
\]
The exponent is quadratic in \(x\). Collecting the second-order term gives the precision
\[
\Sigma^{-1}+H^{T}R^{-1}H,
\]
so the posterior covariance is its inverse. Collecting the linear term gives
\[
x^{T}\left(\Sigma^{-1}\mu+H^{T}R^{-1}y\right),
\]
and completing the square makes the posterior mean \(\Sigma^{\prime}\) times that vector.

For the gain form, the matrix identity
\[
\left(\Sigma^{-1}+H^{T}R^{-1}H\right)^{-1}
=\Sigma-\Sigma H^{T}(H\Sigma H^{T}+R)^{-1}H\Sigma
\]
shows \(\Sigma^{\prime}=(I-KH)\Sigma\). Multiplying the information-form mean by this expression and simplifying gives \(\mu+K(y-H\mu)\).

## Worked example

A scalar state has prior \(x\sim N(0,4)\). One observation \(y=2\) is taken with \(H=1\) and noise variance \(R=1\). Compute the posterior mean, variance and gain.

The gain is
\[
K=\frac{\Sigma H}{H\Sigma H+R}=\frac{4}{4+1}=0.8.
\]
Then
\[
\mu^{\prime}=0+0.8(2-0)=1.6,\qquad
\Sigma^{\prime}=(1-0.8)(4)=0.8.
\]

**Answer.** \(\mu^{\prime}=1.6\), \(\Sigma^{\prime}=0.8\), \(K=0.8\).

**Check.** Use the information form: the posterior precision is \(1/4+1=1.25\), so the variance is \(1/1.25=0.8\). The posterior mean is \(0.8(0/4+2)=1.6\). The gain lies in \([0,1]\), as it must for a scalar model, and the posterior variance is smaller than the prior variance.

### Common mistake

The Kalman gain is not a constant tuned by the designer. It is recomputed at every step from the current prior variance and the observation noise: a diffuse prior gives a gain near one and trusts the data, while a precise prior gives a gain near zero and trusts the model.
