# Optional Stopping

This lesson develops the definition, the main calculation and the interpretation of the idea.

## Stopping times

A stopping time is a random time whose value can be determined from the information available up to that time. The first moment a random walk reaches a level is a stopping time, because at each step you know whether the level has been reached. A time chosen by looking into the future is not.

Optional stopping asks when the identity $E[X_T]=E[X_0]$ holds for a martingale $X$ and a stopping time $T$. The answer is not automatic: the stopped process must be well behaved, and the usual sufficient conditions bound the stopped variables or the stopping time.

## The gambler's ruin calculation

A symmetric random walk on the integers starts at $k$ and stops when it reaches zero or $N$. The probability of reaching $N$ before zero is

$$P=\frac{k}{N}.$$

The expected number of steps until absorption is $k(N-k)$. Both results follow from martingales: the position is a martingale, and the squared position minus the step count is also a martingale.

These formulas are a useful check on a simulation. They also show why a fair game cannot turn a profit in expectation when the stopping rule is honest.

## When the identity fails

Optional stopping can fail when the stopping time is unbounded or the stopped variable is not integrable. A martingale that doubles its stake after every loss can be stopped at the first win with a guaranteed profit, but the expected stake at the stopping time is infinite, so the hypotheses do not hold.

The practical lesson is to verify the conditions rather than apply the identity mechanically. Bounded stopping times and bounded increments are the simplest safe cases.

## Theorem (Optional stopping)

Let \((M_n)\) be a martingale with respect to a filtration \((\mathcal F_n)\)
and let \(\tau\) be a stopping time. If \(\tau\) is bounded, or if \(\tau\) is
almost surely finite with \(\mathbb{E}[\tau]<\infty\) and the increments of \(M\)
are bounded, then
\[
\mathbb{E}[M_\tau]=\mathbb{E}[M_0].
\]

## Proof

Assume first that \(\tau\le N\) for a deterministic \(N\). The stopped process
\(M_{n\wedge\tau}\) is a martingale, because
\[
\mathbb{E}[M_{(n+1)\wedge\tau}\mid\mathcal F_n]
=M_{n\wedge\tau}+\mathbf 1\{\tau>n\}\,\mathbb{E}[M_{n+1}-M_n\mid\mathcal F_n]
=M_{n\wedge\tau}.
\]
Hence \(\mathbb{E}[M_{N\wedge\tau}]=\mathbb{E}[M_0]\), and \(M_{N\wedge\tau}=M_\tau\)
because \(\tau\le N\). For unbounded \(\tau\), apply the result to \(\tau\wedge N\)
and let \(N\to\infty\). Bounded increments together with \(\mathbb{E}[\tau]<\infty\)
give dominated convergence for \(M_{\tau\wedge N}\to M_\tau\), so the identity
passes to the limit.

## Worked example

A symmetric simple random walk starts at \(S_0=2\) and stops at the first time
\(\tau\) that it reaches 0 or 5. Since \(S_n\) is a martingale and \(\tau\) has
finite mean, optional stopping gives \(\mathbb{E}[S_\tau]=S_0=2\). If
\(p=\Pr(S_\tau=5)\), then
\[
2=5p+0\cdot(1-p),
\]
so \(p=2/5\).

**Answer.** \(\Pr(\text{hit }5\text{ before }0)=2/5=0.4\).

**Check.** \(5p=2\) gives \(p=0.4\), and the two exit probabilities \(0.4+0.6=1\) sum
correctly.

### Common mistake

Optional stopping does not apply to every stopping time. The identity
\(\mathbb{E}[M_\tau]=\mathbb{E}[M_0]\) needs a bounded time or an integrability
condition such as bounded increments with \(\mathbb{E}[\tau]<\infty\). A doubling
strategy produces a martingale and a stopping time with \(\mathbb{E}[M_\tau]\ne M_0\)
precisely because the required integrability fails.
