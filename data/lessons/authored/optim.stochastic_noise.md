# Gradient noise

The gradient noise in stochastic descent comes from sampling and is usually assumed bounded or sub-Gaussian.

## Variance

The variance of a one-sample estimate is the variance of the per-sample gradient. A batch divides it by the batch size.

## Bias

Sampling must be uniform or otherwise unbiased. A biased sampler turns the method into descent on a different objective.

## Heavy tails

Bounded variance is weaker than a sub-Gaussian assumption. Heavy-tailed noise needs clipping or robust averaging for the same guarantees.

To check your understanding, compute a batch variance, compute an expectation and clip an outlier.

Noise is a modelling assumption, and the guarantee depends on which one holds.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Estimate the noise floor for \(f(w)=\tfrac12\mu w^2\) with gradient variance \(\sigma^2=4\), step \(0.1\), \(\mu=1\).

**Step 1. Write the recursion.** \(w_{k+1}=(1-\eta\mu)w_k-\eta\epsilon_k\), with \(\epsilon_k\) zero mean and variance \(4\).

**Step 2. Take variances.** At stationarity \(V=(1-\eta\mu)^2V+\eta^2\sigma^2\), so \(V=\eta\sigma^2/(2\mu-\eta\mu^2)\).

**Step 3. Substitute.** \(V=0.4/(2-0.1)=0.211\), giving a root-mean-square error of about \(0.46\).

**Answer.** The iterate does not settle at the optimum; it fluctuates in a ball of that size.

**Check.** Halving the step to \(0.05\) gives \(V=0.2/(1.9975)=0.10\), a smaller ball, which is the expected trade.

## Theorem

For strongly convex \(f\) with \(\mu\)-smoothness and bounded gradient variance, a constant step gives a stationary mean-square error of order \(\eta\sigma^2/\mu\). Reaching expected squared error \(\epsilon\) therefore needs \(\eta=O(\epsilon\mu/\sigma^2)\).

### Common mistake

Attributing the residual error to a bug. The oscillation is the algorithm's stationary distribution, and the remedy is a smaller or averaged step, not a different formula.
