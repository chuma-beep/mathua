# The Weak Law of Large Numbers

**Weak law of large numbers:** for independent observations with mean $\mu$ and finite variance, the sample mean converges in probability to $\mu$.

## Convergence in probability

The sample mean converges in probability to the population mean when, for every positive $\varepsilon$, the probability that the two differ by more than $\varepsilon$ tends to zero. This is a statement about the shrinking chance of a departure, not about any single sequence of averages settling down. The word weak marks it against the stronger almost-sure convergence of the strong law.

## Worked: Chebyshev's bound

The sample mean of $n$ independent observations has the population mean and variance $\sigma^2/n$. Chebyshev's inequality bounds the chance of a departure of at least $\varepsilon$ by $\sigma^2/(n\varepsilon^2)$. With standard deviation two, one hundred observations and a threshold of one, the bound is $4/100 = 0.04$, and it continues to fall as the sample grows.

## Weak versus strong

Almost-sure convergence is strictly stronger than convergence in probability: the strong law implies the weak law, and there are sequences that converge in probability without converging almost surely. The weak law needs only a finite variance for the Chebyshev proof, while the strong law holds under a finite mean. Knowing which mode a result uses is what tells you how strong the hypothesis has to be.

## Theorem (The weak law of large numbers)

Let \(X_1,X_2,\dots\) be independent and identically distributed with finite mean \(\mu\), and let \(\bar X_n=(X_1+\cdots+X_n)/n\). Then for every \(\varepsilon>0\),
\[
P\big(|\bar X_n-\mu|\ge\varepsilon\big)\to0,
\]
that is, \(\bar X_n\to\mu\) in probability.

## Proof

Assume first that the variance \(\sigma^2\) is finite. Then \(\mathbb{E}[\bar X_n]=\mu\) and \(\mathrm{Var}(\bar X_n)=\sigma^2/n\). Chebyshev's inequality gives
\[
P\big(|\bar X_n-\mu|\ge\varepsilon\big)\le\frac{\sigma^2}{n\varepsilon^2}\to0 .
\]
When the variance is infinite but the mean is finite, truncate each \(X_i\) at level \(n\) and apply the variance bound to the truncated variables; the truncation error is controlled by integrability of \(|X_1|\), and the two errors both vanish as \(n\to\infty\). The finite-mean hypothesis is what makes the truncation argument close.

### Common mistake

The weak law needs a finite mean. The standard Cauchy distribution has no mean, and its sample average has the same Cauchy law for every \(n\); it does not concentrate. A finite variance is sufficient but not necessary, so its absence does not by itself disprove the law.
