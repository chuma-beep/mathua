# Bayesian credible intervals

A credible interval is a posterior interval with a stated posterior probability.

## Form the posterior

Combine the prior with the likelihood by Bayes' theorem. For a beta prior and binomial data the posterior is beta with updated parameters. The posterior summarises all uncertainty after seeing the data.

## Find the interval

Choose the equal-tailed or highest-posterior-density interval. The equal-tailed interval cuts the same posterior probability from each tail. The interval is read from the posterior distribution.

## Interpret the prior effect

A concentrated prior pulls the posterior toward its mean. A weak prior lets the data dominate. The interval width reflects both the prior and the sample size.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

A Beta\((2,3)\) prior is placed on a success probability, and 10 trials produce 7 successes. Find the posterior, its mean and an approximate 95 percent equal-tailed interval.

1. The beta prior is conjugate to the binomial likelihood, so the posterior is
\[
\mathrm{Beta}(2+7,\,3+3)=\mathrm{Beta}(9,6).
\]
2. The posterior mean is
\[
\frac{9}{9+6}=\frac{9}{15}=0.6.
\]
3. The posterior variance is
\[
\frac{9\cdot6}{(15)^2(16)}=\frac{54}{3600}=0.015,
\]
so the posterior standard deviation is about \(0.1225\).
4. A normal approximation to the posterior gives the equal-tailed 95 percent interval
\[
0.6\pm1.96(0.1225),
\]
roughly from \(0.36\) to \(0.84\). Exact beta quantiles from software would replace these endpoints.

## Derivation

Bayes' theorem combines the prior density \(\pi(p)\) with the likelihood \(L(p)\propto p^s(1-p)^f\) to give the posterior
\[
\pi(p\mid s,f)\propto p^{s+\alpha-1}(1-p)^{f+\beta-1},
\]
which is the beta density with parameters \(\alpha+s\) and \(\beta+f\). The normalising constant is the reciprocal of the beta function, so the posterior is proper whenever the parameters are positive. The posterior mean can be written as a weighted average of the prior mean and the sample proportion,
\[
\frac{\alpha+s}{\alpha+\beta+n}
=\frac{\alpha+\beta}{\alpha+\beta+n}\cdot\frac{\alpha}{\alpha+\beta}
+\frac{n}{\alpha+\beta+n}\cdot\frac{s}{n},
\]
so a concentrated prior, with a large \(\alpha+\beta\), pulls the estimate toward its own mean, while a large sample lets the data dominate. A credible interval is a direct posterior probability statement: 95 percent of the posterior mass lies inside it, given the model and the prior.

### Common mistake

A credible interval is not a confidence interval. The credible statement is conditional on the observed data and the prior, while the confidence statement is about repeated sampling. The two can agree numerically under a flat prior, but their interpretations differ.
