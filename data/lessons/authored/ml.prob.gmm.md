# Gaussian mixture models

A Gaussian mixture writes the density as a weighted sum of Gaussian components. Each component owns a mean and a covariance, and the weights form a probability vector.

## Parameter count

A mixture of \(K\) full-covariance components in \(d\) dimensions has \(K(2d+1)\) parameters before the weights. The weights add \(K-1\) free values.

## Responsibilities

The responsibility of a component is its posterior probability given a point. Responsibilities over all components sum to one for each point.

## The EM update

The M step sets each mean to the responsibility-weighted average. The covariance uses the same weights around that mean.

To check your understanding, count means and covariances, compute a responsibility and weight the mean.

A mixture models a multimodal density with local Gaussian pieces.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a Gaussian mixture is fitted by expectation maximisation)

With $p(x)=\sum_k\pi_k\mathcal N(x;\mu_k,\Sigma_k)$, the EM algorithm alternates the responsibilities $\gamma_{ik}=\pi_k\mathcal N(x_i;\mu_k,\Sigma_k)/\sum_j\pi_j\mathcal N(x_i;\mu_j,\Sigma_j)$ with the updates $\pi_k=\frac1n\sum_i\gamma_{ik}$, $\mu_k=\sum_i\gamma_{ik}x_i/\sum_i\gamma_{ik}$; the log-likelihood increases at every step.

## Proof

The E-step computes the posterior over the latent component labels, which is a lower bound on the log-likelihood by Jensen's inequality. The M-step maximises that bound, and because the bound touches the log-likelihood at the current parameters, the likelihood cannot decrease. Alternating therefore produces a monotone sequence bounded above.

## Worked example

**Step 1.** Two components with $\pi_1=\pi_2=0.5$, means 0 and 4, variance 1; point $x=1$.
**Step 2.** Densities $0.2420$ and $0.0044$; responsibilities $0.982$ and $0.018$.
**Step 3.** The point is assigned almost entirely to the first component.

**Answer.** responsibility $0.982$ for the first component.

**Check.** The densities stand in ratio $55:1$, so the posterior is dominated by the nearer component, as the formula gives.

### Common mistake

using hard assignments and calling it EM; the soft responsibilities are what make the likelihood increase monotonically.
