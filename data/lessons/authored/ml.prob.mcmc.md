# Markov chain Monte Carlo

Markov chain Monte Carlo draws correlated samples whose long-run distribution is the target posterior. A transition kernel leaves the target invariant, and the chain mixes towards it.

## The transition matrix

A chain on \(n\) states has an \(n \times n\) transition matrix. Each row sums to one because every state chooses a next state.

## Stationarity

A distribution is stationary when one transition leaves it unchanged. The target is stationary by construction, not by luck.

## Burn-in and autocorrelation

Early samples depend on the starting point, so they are discarded as burn-in. The autocorrelation time sets how many samples are needed for a given effective sample size.

To check your understanding, count the matrix entries, test invariance and choose a burn-in.

A Markov chain explores the posterior, and diagnostics decide whether it has mixed.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (MCMC estimates expectations under a stationary chain)

A Markov chain with transition kernel $P$ and invariant distribution $\pi$ satisfies $\frac1N\sum_{i=1}^Nf(x_i)\to E_\pi[f]$ for $\pi$-almost every start; the variance of the estimate is $\sigma_f^2\tau/N$ where $\tau=1+2\sum_{k\ge1}\rho_k$ is the integrated autocorrelation time.

## Proof

The ergodic theorem for Markov chains gives the almost-sure convergence, and the central limit theorem for martingale differences gives the asymptotic variance. The factor $\tau$ accounts for the correlation between successive draws: positive autocorrelation reduces the effective sample size to $N/\tau$, which is why thinning and better proposals help.

## Worked example

**Step 1.** $N=10^4$ draws, autocorrelation $\rho_1=0.8$ decaying geometrically.
**Step 2.** Then $\tau=1+2(0.8+0.64+\cdots)=1+2(4)=9$.
**Step 3.** The effective sample size is $10^4/9=1111$.

**Answer.** effective sample size $1111$, so the standard error is three times that of independent draws.

**Check.** The geometric sum $\sum_{k\ge1}0.8^k=4$ gives $\tau=9$, matching the formula exactly.

### Common mistake

reporting the raw draw count as the sample size; the autocorrelation can make the effective size an order of magnitude smaller.
