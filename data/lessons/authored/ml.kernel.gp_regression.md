# Gaussian process regression

Gaussian process regression is Bayesian linear regression in a feature space fixed by a kernel. The posterior mean is a kernel-weighted combination of the observed targets.

## The posterior mean

The mean at a test point is \(k_*^T(K+\sigma^2 I)^{-1}y\). The vector \(k_*\) holds the kernel values between the test point and the training inputs.

## The posterior variance

The variance is the prior variance minus a quadratic form in the same kernel vector. It falls to the noise level at an observed input.

## The marginal likelihood

The log marginal likelihood has a fit term, a complexity term and a constant. Maximising it tunes the kernel hyperparameters.

To check your understanding, build the kernel vector, subtract the quadratic form and name the three terms.

Gaussian process regression is kernel ridge regression with a calibrated variance.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Gaussian process posterior is conjugate)

With prior $f\sim\mathcal{GP}(0,k)$ and Gaussian noise $\sigma^2$, the posterior at test points $X_*$ given training $(X,y)$ is Gaussian with
$$\mu_*=K_{*}(K+\sigma^2I)^{-1}y,\qquad \Sigma_*=K_{**}-K_{*}(K+\sigma^2I)^{-1}K_{*}^{\mathsf T}.$$

## Proof

The joint distribution of $y$ and $f_*$ is Gaussian with covariance blocks $K+\sigma^2I$, $K_*^{\mathsf T}$, $K_{**}$. Conditioning a Gaussian on a linear observation gives the standard formulas: the mean is the cross-covariance times the inverse of the observation covariance times the observation, and the covariance is the prior minus the same reduction. No approximation is involved.

## Worked example

**Step 1.** One training point $x=0$, $y=1$; kernel $k=\exp(-(x-x')^2/2)$, noise $\sigma^2=0.1$; predict at $x_*=1$.
**Step 2.** $k_*=0.6065$, $K+\sigma^2I=1.1$, so $\mu_*=0.6065/1.1=0.5514$.
**Step 3.** $\Sigma_*=1-0.6065^2/1.1=1-0.3344=0.6656$.

**Answer.** posterior mean $0.5514$ with variance $0.6656$.

**Check.** Far from the data the mean returns to the prior 0 and the variance to 1, which the formula gives as $k_*\to0$.

### Common mistake

ignoring the noise term and inverting $K$; the posterior then interpolates the data exactly and the variance collapses to zero at the training points.
