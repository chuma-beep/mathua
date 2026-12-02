# The Poisson Distribution

This lesson develops the definition, the main calculation and the interpretation of the idea.

## Counting rare events

A Poisson random variable counts how many events occur in a fixed interval when the events arrive independently and at a constant average rate. The rate is written $\lambda$, and it is the expected count in one interval.

The distribution is appropriate for calls arriving at a desk, radioactive decays in a minute, or typing errors on a page. It is not appropriate when events cluster, because clustering makes one arrival more likely to bring another and breaks the independence the model assumes.

The interval matters. A rate of three events per hour becomes a rate of one event per twenty minutes, and the parameter must match the interval the question asks about.

## The Poisson formula

For a nonnegative integer $k$,

$$P(X=k)=e^{-\lambda}\frac{\lambda^k}{k!}.$$

The factor $e^{-\lambda}$ normalises the probabilities so that they sum to one. The factor $\lambda^k$ grows with the count, and $k!$ eventually grows faster, which is why the distribution has a peak and then a long right tail.

The mean and the variance are both $\lambda$. That equality is a quick check on a fitted model: data whose variance is much larger than its mean are overdispersed and need a different model.

## Working with the formula

To find $P(X=0)$, set $k=0$. Since $0!=1$ and $\lambda^0=1$, the result is $e^{-\lambda}$. To find $P(X\le 1)$, add $P(X=0)$ and $P(X=1)$.

For large $\lambda$ the distribution is approximately normal with mean $\lambda$ and variance $\lambda$. The approximation is better near the centre than in the tails, and a continuity correction improves it when a discrete count is compared with a continuous normal curve.

## Theorem (the Poisson law as a limit of binomials)

If $X_n$ is binomial with $n$ trials and success probability $\lambda/n$, then $P(X_n=k)\to e^{-\lambda}\lambda^k/k!$ as $n\to\infty$; the limit law has mean and variance both equal to $\lambda$.

## Proof

Write $P(X_n=k)=\frac{n(n-1)\cdots(n-k+1)}{k!}\left(\frac\lambda n\right)^k\left(1-\frac\lambda n\right)^{n-k}$. The falling factorial divided by $n^k$ tends to 1, the factor $(1-\lambda/n)^{-k}$ tends to 1, and $(1-\lambda/n)^n\to e^{-\lambda}$, so the product tends to $e^{-\lambda}\lambda^k/k!$. Both moments of the binomial, $np=\lambda$ and $np(1-p)=\lambda(1-\lambda/n)$, converge to $\lambda$.

## Worked example

A call centre receives 3 calls per minute on average. Find $P(X=0)$ and $P(X\ge3)$.

**Step 1.** $P(X=0)=e^{-3}=0.04979$.

**Step 2.** $P(X=1)=3e^{-3}=0.1494$ and $P(X=2)=4.5e^{-3}=0.2240$.

**Step 3.** $P(X\ge3)=1-(0.04979+0.1494+0.2240)=0.5768$.

**Answer.** $P(X=0)=0.0498$ and $P(X\ge3)=0.5768$.

**Check.** The three computed masses plus the tail sum to 1, and the mean 3 lies inside the support with $P(X\ge3)$ above one half, as the median of a Poisson at mean 3 is 3.

### Common mistake

using the Poisson for a fixed number of trials where the binomial applies. The Poisson limit needs $n$ large with $np$ fixed, and at $n=4$, $p=0.75$ the two laws differ noticeably.
