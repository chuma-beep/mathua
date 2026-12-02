# Random Walks

**Random walk:** the partial sum $S_n$ of a sequence of independent steps, each plus one with some probability $p$ and minus one otherwise.

## Steps and partial sums

A random walk accumulates independent increments, so its mean and variance grow linearly in the number of steps. Each step contributes the same mean and the same variance, and independence makes the variances add. This linear accumulation is what distinguishes a walk from a stationary process.

## Worked: variance after several steps

A step is plus one with probability one half and minus one otherwise, so it has mean zero and variance one. After ten steps the sum has variance ten, because independent variances add. When the step probabilities are unequal the per-step variance is four times the product of the two probabilities, and the walk acquires a drift as well.

## Recurrence and transience

The simple symmetric walk in one dimension returns to its starting point almost surely and does so infinitely often. The same walk on the two-dimensional lattice is also recurrent, but in three dimensions it becomes transient and may never return. This dimensional change in behaviour is one of the most surprising facts in the subject and is not visible from the one-dimensional intuition alone.

## Theorem (The simple random walk is a martingale)

Let \(S_0=0\) and \(S_n=\sum_{i=1}^nX_i\), where the \(X_i\) are independent with \(P(X_i=1)=P(X_i=-1)=1/2\). Then \(S_n\) is a martingale with respect to its natural filtration, and \(S_n^2-n\) is also a martingale. Consequently \(\mathbb{E}[S_n]=0\) and \(\mathrm{Var}(S_n)=n\).

## Proof

Since \(X_{n+1}\) is independent of \(\mathcal{F}_n\) and has mean zero and variance one,
\[
\mathbb{E}[S_{n+1}\mid\mathcal{F}_n]=\mathbb{E}[S_n+X_{n+1}\mid\mathcal{F}_n]=S_n+\mathbb{E}[X_{n+1}]=S_n .
\]
For the square,
\[
\mathbb{E}[S_{n+1}^2\mid\mathcal{F}_n]
=\mathbb{E}[S_n^2+2S_nX_{n+1}+X_{n+1}^2\mid\mathcal{F}_n]
=S_n^2+2S_n\mathbb{E}[X_{n+1}]+1=S_n^2+1 .
\]
Subtracting \(n+1\) from the left and \(n\) from the right shows that \(S_{n+1}^2-(n+1)\) has conditional expectation \(S_n^2-n\). Taking expectations in the two identities gives \(\mathbb{E}[S_n]=0\) and \(\mathbb{E}[S_n^2]=n\).

### Common mistake

The simple symmetric walk is recurrent in one and two dimensions but transient in three. It is not true that a random walk returns to its starting point in every dimension. The dimension enters through the expected number of returns, which is infinite only up to dimension two.
