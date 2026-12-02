# Predictive distributions

A predictive distribution answers a question about data not yet seen, after some data have been seen. It is a distribution over an observable outcome, not over the parameter. This distinction carries the whole content of the idea: the parameter has a posterior, and the next observation has a predictive law obtained by averaging the sampling model over that posterior.

## Definition and Assumptions

Let \(y\) be the next observation, \(\theta\) the parameter and \(D\) the data already observed. The posterior predictive density or mass is

\[
p(y \mid D) = \int p(y \mid \theta)\, p(\theta \mid D)\, d\theta .
\]

Three factors appear and each has a job. The sampling model \(p(y \mid \theta)\) says what the next observation would look like if the parameter were known. The posterior \(p(\theta \mid D)\) says what the data leave plausible. The integral averages the first over the second, so no single parameter value is substituted.

**Assumptions.** Taking the posterior as the complete summary of the data assumes the observations are exchangeable, so their order carries no information, and that they are conditionally independent given \(\theta\). The integral also assumes the sampling model is correctly specified: if the true data-generating process is outside the model family, the predictive is the best answer inside a wrong model, not a correct answer. Nothing here assumes the prior is "true"; it assumes the prior is the belief being updated.

**Parameter uncertainty and observation uncertainty.** The posterior \(p(\theta \mid D)\) carries parameter uncertainty: it narrows as data accumulate but never vanishes at finite sample size. The sampling model carries observation uncertainty: even if \(\theta\) were known exactly, the next outcome would still be random. A predictive distribution contains both. For the law of total variance,

\[
\operatorname{Var}(y \mid D) = \mathbb{E}\big[\operatorname{Var}(y \mid \theta) \,\big|\, D\big] + \operatorname{Var}\big(\mathbb{E}[y \mid \theta] \,\big|\, D\big).
\]

The first term is observation noise and the second is parameter uncertainty. Reporting only one of them understates the spread of what will actually be seen.

## The Beta-Bernoulli model

Take a Bernoulli sampling model \(p(y \mid \theta) = \theta^{y}(1-\theta)^{1-y}\) with a \(\mathrm{Beta}(a,b)\) prior. After \(s\) successes and \(f\) failures the posterior is \(\mathrm{Beta}(a+s,\, b+f)\), because the Beta is conjugate to the Bernoulli likelihood.

The predictive probability of success is

\[
p(y=1 \mid D) = \int_0^1 \theta \cdot \frac{\theta^{a+s-1}(1-\theta)^{b+f-1}}{B(a+s,b+f)}\, d\theta
= \frac{a+s}{a+b+s+f},
\]

using \(\int_0^1 \theta^{a+s}(1-\theta)^{b+f-1} d\theta = B(a+s+1,\, b+f)\) and \(B(\alpha+1,\beta) = \frac{\alpha}{\alpha+\beta} B(\alpha,\beta)\). The formula is the posterior mean of \(\theta\), which happens because the outcome is a linear functional of \(\theta\). It is not a general identity.

**Example.** With \(\mathrm{Beta}(2,3)\) and data \(s=4\), \(f=1\), the posterior is \(\mathrm{Beta}(6,4)\). The predictive probability of success is \(6/10 = 0.6\). The predictive probability of two successes in the next two trials is

\[
\mathbb{E}[\theta^2 \mid D] = \frac{6 \cdot 7}{10 \cdot 11} = \frac{42}{110} \approx 0.3818,
\]

which is not \(0.6^2 = 0.36\). Squaring the predictive probability of one success would treat the two trials as independent with \(\theta\) fixed at its posterior mean, and that discards parameter uncertainty.

## Interpretation

The predictive mean is \(\mathbb{E}[y \mid D]\), and for a Bernoulli outcome it equals the predictive success probability. A predictive probability is therefore a derived quantity, not a coordinate part of the distribution. Saying a predictive distribution "has three parts, the distribution, the mean and a probability" mistakes one object and two summaries of it for three objects.

The predictive differs from the posterior in what it describes. The posterior describes \(\theta\), an unobservable quantity, and its spread is parameter uncertainty. The predictive describes \(y\), an observable, and its spread includes observation noise. A narrow posterior with a noisy sampling model still yields a wide predictive.

Two checks worth applying to any predictive answer. First, does it lie in the support of the observable? A probability outside \([0,1]\) or a count that is negative signals an averaging mistake. Second, does it shrink toward a degenerate law as data accumulate? Under a correct model with a fixed true parameter the posterior concentrates and the predictive converges to the sampling law at the true parameter. It does not collapse to a point, because observation uncertainty remains.

## Theorem (The posterior predictive distribution)

Given data \(x\) and a posterior \(\pi(\theta\mid x)\), the predictive density of a new observation \(X_{n+1}\) is
\[
p(x_{n+1}\mid x)=\int f(x_{n+1}\mid\theta)\,\pi(\theta\mid x)\,d\theta .
\]
For the Beta\((a,b)\) prior with \(s\) successes and \(f\) failures in \(n\) Bernoulli trials, this is the beta-binomial law, and in particular
\[
P(X_{n+1}=1\mid x)=\frac{a+s}{a+b+n}.
\]

## Proof

The predictive density is the conditional density of \(X_{n+1}\) given \(x\) after integrating out the parameter, which is the law of total probability for densities:
\[
p(x_{n+1}\mid x)=\int f(x_{n+1}\mid\theta)\pi(\theta\mid x)\,d\theta .
\]
For the beta posterior, the one-step probability is
\[
\int_0^1\theta\,\frac{\theta^{a+s-1}(1-\theta)^{b+f-1}}{B(a+s,b+f)}\,d\theta
=\frac{B(a+s+1,b+f)}{B(a+s,b+f)} .
\]
Using \(B(u+1,v)=B(u,v)\,u/(u+v)\) gives the ratio \((a+s)/(a+s+b+f)=(a+s)/(a+b+n)\).

### Common mistake

The predictive probability is not \(f(x_{n+1}\mid\hat\theta)\) with \(\hat\theta\) the posterior mean. That plug-in rule ignores posterior uncertainty. For the Beta\((2,2)\) prior with one success out of one trial, the posterior mean is \(3/5\), but the predictive probability of the next success is also \(3/5\) only because the numbers coincide here. With a Beta\((1,1)\) prior and zero successes in two trials the posterior mean is \(1/3\), while the predictive probability of success is \(1/5\).
