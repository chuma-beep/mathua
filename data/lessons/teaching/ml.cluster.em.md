# Expectation-maximization

## Latent assignments

Expectation-maximization fits models with unobserved variables, such as the component that generated each point in a mixture. The expectation step computes the posterior probability of each assignment given the current parameters.

For two equally weighted components with densities p and q, the responsibility of the first component is p divided by p plus q. The responsibilities of all components for one point sum to one.

## The maximization step

The maximization step updates each component using the responsibilities as soft weights. Means become weighted averages, and covariances become weighted outer products of deviations.

Each full iteration cannot decrease the observed-data likelihood. The guarantee is monotone improvement rather than a fixed number of iterations.

## Counting parameters

A Gaussian mixture with k components in d dimensions and full covariances stores k means, k covariance matrices and k minus one free mixture weights. Each full covariance contributes d times d plus one divided by two entries.

The covariance part alone therefore has k times d times d plus one divided by two parameters, which grows quadratically in the dimension.

## Theorem (EM increases the likelihood monotonically)

For a latent variable model, the E-step sets $q(z)=p(z\mid x,\theta_t)$ and the M-step maximises $E_q[\log p(x,z\mid\theta)]$ over $\theta$; the log-likelihood $L(\theta)$ is nondecreasing in $t$.

## Proof

For any $q$, $\log p(x\mid\theta)\ge E_q[\log p(x,z\mid\theta)]+H(q)$, with equality when $q$ is the posterior. The E-step makes the bound tight at $\theta_t$, and the M-step can only increase the bound, so $L(\theta_{t+1})\ge$ bound$(\theta_{t+1})\ge$ bound$(\theta_t)=L(\theta_t)$.

## Worked example

**Step 1.** Two-component mixture with likelihood $L_t=-3.0$.
**Step 2.** The E-step sets the bound to exactly $-3.0$ at the current parameters.
**Step 3.** The M-step raises the bound to $-2.8$, so the new likelihood is at least $-2.8$.

**Answer.** likelihood rises from $-3.0$ to at least $-2.8$.

**Check.** The bound is tight only after the E-step, which is why the monotonicity holds only for the full alternation.

### Common mistake

running several M-steps without a fresh E-step; the bound is no longer tight and the likelihood can fall.
