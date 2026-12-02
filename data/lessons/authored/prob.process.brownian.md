# Brownian motion

Brownian motion is the continuous-time limit of a random walk. Its increments are Gaussian, independent over disjoint intervals and stationary.

## Gaussian increments

Standard Brownian motion starts at zero. The increment over an interval of length t has mean zero and variance t. Disjoint increments are independent, which makes the process a continuous Gaussian process.

## Covariance

The covariance of B_s and B_t is the smaller of s and t. If s is smaller, the later increment is independent of the earlier value. This covariance kernel is the defining positive-definite kernel of Brownian motion.

## Hitting probabilities

For driftless Brownian motion started at zero, the probability of hitting a before negative b is b divided by a plus b. The scale function is linear, which makes the hitting probability a ratio of distances. Multiplying by a plus b clears the fraction.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (quadratic variation)

Let \(0=t_0<t_1<\dots<t_n=t\) be a partition of \([0,t]\) with mesh \(\max_i(t_i-t_{i-1})\to0\), and let
\[
Q_n=\sum_{i=1}^{n}\left(B_{t_i}-B_{t_{i-1}}\right)^{2}.
\]
Then \(Q_n\to t\) in probability, and \(E[(Q_n-t)^{2}]\to0\).

## Proof

The increments \(\Delta B_i=B_{t_i}-B_{t_{i-1}}\) are independent with mean \(0\) and variance \(\Delta t_i=t_i-t_{i-1}\). Hence
\[
E[Q_n]=\sum_{i=1}^{n}E[(\Delta B_i)^{2}]=\sum_{i=1}^{n}\Delta t_i=t.
\]
For a centred normal variable, \(\operatorname{Var}(Z^{2})=2(\operatorname{Var}Z)^{2}\), so
\[
\operatorname{Var}(Q_n)=\sum_{i=1}^{n}2(\Delta t_i)^{2}
\le 2\left(\max_i\Delta t_i\right)\sum_{i=1}^{n}\Delta t_i
=2t\,\mathrm{mesh}.
\]
Thus \(E[(Q_n-t)^{2}]=\operatorname{Var}(Q_n)\to0\), which is convergence in \(L^{2}\) and therefore in probability.

## Worked example

Split \([0,1]\) into \(n=100\) equal subintervals and form the sum of squared Brownian increments. Give its mean and standard deviation.

Each increment has variance \(\Delta t=1/100\). The mean of the sum is \(100\cdot(1/100)=1\). The variance is
\[
100\cdot2\left(\frac{1}{100}\right)^{2}=\frac{2}{100}=0.02,
\]
so the standard deviation is \(\sqrt{0.02}\approx0.1414\).

**Answer.** Mean \(1\), standard deviation \(0.1414\). The sum concentrates near the length of the interval as the partition is refined.

**Check.** The variance formula uses the square of the increment variance: \(\operatorname{Var}(\Delta B^{2})=2(\Delta t)^{2}\), not \(2\Delta t\). With \(100\) terms of size \(10^{-4}\) the total is \(0.02\), and its square root is \(0.1414\).

### Common mistake

Brownian paths are continuous, but their total variation is infinite on every interval almost surely. Quadratic variation is the finite quantity: it equals the elapsed time, which is why stochastic integrals are built on squared increments rather than on ordinary lengths.
