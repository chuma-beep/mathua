# Conjugate priors

A prior is conjugate to a likelihood when the posterior stays in the same family as the prior, so an update is a change of parameters rather than a new distribution. The Beta family with a Bernoulli or binomial likelihood is the standard case, and it is worked out here in full.

## Posterior parameters

Let the prior be \(\theta \sim \mathrm{Beta}(\alpha,\beta)\), with density proportional to \(\theta^{\alpha-1}(1-\theta)^{\beta-1}\) on \([0,1]\). Given \(s\) successes and \(f\) failures, the likelihood is proportional to \(\theta^{s}(1-\theta)^{f}\). Bayes' rule multiplies the two kernels:

\[
p(\theta \mid s,f) \propto \theta^{\alpha+s-1}(1-\theta)^{\beta+f-1}.
\]

That is the kernel of \(\mathrm{Beta}(\alpha+s,\beta+f)\), so the family is closed under the update and the parameters move by

\[
\alpha \mapsto \alpha+s, \qquad \beta \mapsto \beta+f.
\]

Closure is the whole content of conjugacy: the normalising constant is the only quantity that had to be computed.

**Example.** With \(\alpha = 2\), \(\beta = 3\), \(s = 4\) and \(f = 1\), the posterior is \(\mathrm{Beta}(6,4)\).

## Posterior mean

For \(\mathrm{Beta}(\alpha,\beta)\) the mean is \(\alpha/(\alpha+\beta)\), so after the update

\[
E[\theta \mid s,f] = \frac{\alpha+s}{\alpha+\beta+s+f}.
\]

The prior mean \(\alpha/(\alpha+\beta)\) is a weighted average of itself and the observed success rate \(s/(s+f)\), with weights proportional to the prior strength \(\alpha+\beta\) and the sample size \(s+f\). This is not a shrinkage slogan: it is the arithmetic of the two parameter counts.

**Example.** With prior \(\mathrm{Beta}(2,3)\), four successes and one failure give mean \(6/10 = 0.6\). The prior mean was \(0.4\) and the observed rate was \(0.8\). The sample size \(5\) equals the prior strength \(5\), so the posterior mean is exactly the midpoint of the two.

The posterior parameters \(\alpha+s\) and \(\beta+f\) are positive integers. The posterior mean and the predictive probability are real numbers, usually rational and not integers.

## Predictive

The posterior predictive probability of success on the next trial is the posterior mean, because the next observation is Bernoulli with parameter \(\theta\):

\[
P(y_{\text{next}} = 1 \mid s,f) = E[\theta \mid s,f] = \frac{\alpha+s}{\alpha+\beta+s+f}.
\]

For two future trials the trials are conditionally independent given \(\theta\), so the probability is an average of \(\theta^2\), which is not the square of the mean:

\[
P(y_1 = y_2 = 1 \mid s,f) = \frac{(\alpha+s)(\alpha+s+1)}{(\alpha+\beta+s+f)(\alpha+\beta+s+f+1)}.
\]

**Example.** With \(\mathrm{Beta}(2,3)\) after four successes and one failure, one future success has probability \(0.6\), while two have probability \((6 \cdot 7)/(10 \cdot 11) = 42/110 \approx 0.3818\). Squaring \(0.6\) gives \(0.36\), which is the answer a plug-in rule would give and is not the predictive probability.

Conjugacy is a computational convenience, not an assumption about the world: the model still has to match the data, and a conjugate prior can be a poor description. The next concept, the predictive distribution, separates the parameter uncertainty shown here from the observation model itself.

## Theorem (Beta-Bernoulli conjugacy)

Let \(X_1,\dots,X_n\mid\theta\) be independent Bernoulli\((\theta)\) and let \(\theta\) have a Beta\((a,b)\) prior. After observing \(s\) successes and \(f=n-s\) failures, the posterior is Beta\((a+s,b+f)\). The family of beta distributions is therefore conjugate to the Bernoulli likelihood.

## Proof

The prior density is
\[
\pi(\theta)=\frac{\theta^{a-1}(1-\theta)^{b-1}}{B(a,b)},\qquad 0<\theta<1 .
\]
The likelihood of the sample depends on the data only through \(s\), because
\[
\prod_{i=1}^n\theta^{X_i}(1-\theta)^{1-X_i}=\theta^s(1-\theta)^{n-s}.
\]
Multiplying and ignoring constants that do not contain \(\theta\),
\[
\pi(\theta\mid x)\propto\theta^{a+s-1}(1-\theta)^{b+n-s-1}.
\]
The right side has the kernel of a Beta\((a+s,b+n-s)\) density. Since the posterior is a density and the beta normalising constant is determined by its parameters, the constant of proportionality is exactly \(1/B(a+s,b+n-s)\), so the posterior is that beta distribution.

### Common mistake

Conjugacy does not mean the posterior mean equals the prior mean. With a Beta\((2,2)\) prior and one success, the posterior is Beta\((3,2)\), whose mean is \(3/5=0.6\) rather than \(1/2\). The data pulled the mean, as it should. Conjugacy preserves the family, not the summary numbers.
