# Bayesian optimisation

Bayesian optimisation fits a surrogate to an expensive objective and chooses the next point by maximising an acquisition function. Exploration and exploitation are balanced by that choice rather than by a fixed schedule.

## The surrogate

A Gaussian process is the usual surrogate. It supplies a posterior mean and variance at every candidate point.

## Acquisition

Expected improvement integrates the improvement over the posterior. Upper confidence bounds combine mean and variance with a single weight.

## The cost of a round

Each round costs one objective evaluation plus the surrogate update. The update is cheap relative to a costly experiment.

To check your understanding, fit the surrogate, maximise expected improvement and count evaluations.

Bayesian optimisation spends evaluations where the surrogate says the payoff or the information is largest.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (acquisition functions balance exploration and exploitation)

With a Gaussian process surrogate, expected improvement is
$$\mathrm{EI}(x)=(\mu(x)-f^+)\Phi(z)+\sigma(x)\phi(z),\qquad z=\frac{\mu(x)-f^+}{\sigma(x)},$$
where $f^+$ is the best observed value; it is large where the mean is promising or the uncertainty is large.

## Proof

The improvement is $\max(0,f(x)-f^+)$, whose expectation under the Gaussian posterior can be computed in closed form: splitting the integral at $f^+$ and substituting $t=(y-\mu)/\sigma$ gives the two terms above. The first term rewards a high mean, the second rewards high variance, which is the exploration-exploitation trade made explicit.

## Worked example

**Step 1.** $\mu=1.5$, $\sigma=0.5$, $f^+=1.2$, so $z=0.6$.
**Step 2.** $\Phi(0.6)=0.7257$, $\phi(0.6)=0.3332$.
**Step 3.** $\mathrm{EI}=0.3(0.7257)+0.5(0.3332)=0.2177+0.1666=0.3843$.

**Answer.** expected improvement $0.3843$.

**Check.** At a point with $\sigma=0$ the second term vanishes and the improvement is $\max(0,\mu-f^+)$, which is the pure exploitation limit.

### Common mistake

maximising the posterior mean only; the search then never revisits uncertain regions and gets stuck in the first basin it finds.
