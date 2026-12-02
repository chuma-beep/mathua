# Convergence in Probability

**Convergence in probability:** a sequence $X_n$ converges to $X$ when, for every positive $\varepsilon$, the probability that the two differ by more than $\varepsilon$ tends to zero.

## The epsilon condition

The requirement is that for each fixed tolerance the chance of exceeding it can be made as small as we like by taking the index large enough. The tolerance is fixed first and the probability then shrinks, so the statement controls the size of a typical departure rather than the behaviour of any one sequence. This is the weakest of the modes of convergence.

## Relation to distributional convergence

Convergence in probability implies convergence in distribution, because controlling the distance between the variables controls their laws. The reverse implication fails in general, since convergence in distribution constrains only the marginal laws and says nothing about how the variables are related to one another. The two notions coincide only when the limit is a constant.

## The weak law as its home

The weak law of large numbers is exactly the statement that the sample mean converges in probability to the population mean. Its Chebyshev proof needs a finite variance, and the epsilon condition is what the resulting bound feeds into. Convergence in probability is the natural language for laws of large numbers.

## Theorem (convergence in probability)

A sequence converges to $X$ in probability when $P(|X_n-X|>\varepsilon)\to0$ for every $\varepsilon>0$. This holds if and only if every subsequence has a further subsequence that converges to $X$ almost surely. Convergence in probability implies convergence in distribution, and the converse holds exactly when the limit is a constant.

## Proof

The subsequence criterion: if $X_n\to X$ in probability, choose $n_k$ with $P(|X_{n_k}-X|>2^{-k})\le2^{-k}$; the sum is finite, so Borel-Cantelli makes the chosen subsequence converge almost surely. Conversely, if convergence in probability failed, some $\varepsilon$ and some subsequence would keep $P(|X_{n_k}-X|>\varepsilon)\ge\delta>0$, and no further subsequence could converge almost surely, since almost-sure convergence forces those probabilities to zero. For the distributional claim, $P(X_n\le x)\le P(X\le x+\varepsilon)+P(|X_n-X|>\varepsilon)$ and the symmetric bound squeeze the distribution functions. When the limit is the constant $c$, distributional convergence gives $P(|X_n-c|>\varepsilon)\to0$ directly.

## Worked example

Let $X_n=1$ with probability $1/n$ and $X_n=0$ otherwise. Show that $X_n\to0$ in probability.

**Step 1.** For $0<\varepsilon<1$, the event $|X_n|>\varepsilon$ is exactly $\{X_n=1\}$.

**Step 2.** $P(|X_n|>\varepsilon)=1/n\to0$.

**Step 3.** Hence $X_n\to0$ in probability.

**Answer.** $X_n\to0$ in probability.

**Check.** The mean is $E[X_n]=1/n\to0$, but the sum $\sum1/n$ diverges, so Borel-Cantelli does not give almost-sure convergence; in fact $X_n=1$ infinitely often with probability one, so the sequence does not converge almost surely.

### Common mistake

concluding almost-sure convergence from convergence in probability. The two modes differ precisely on sequences whose bad events recur with non-summable probability, as in this example.
