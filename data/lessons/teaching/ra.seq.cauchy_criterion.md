# The Cauchy Criterion for Series

**Cauchy criterion for series:** a series converges exactly when, beyond some position, the sum of any block of consecutive later terms can be made smaller than any prescribed positive number.

## The statement

A series converges exactly when for every positive epsilon there is a position N such that the sum of the terms from any position after N up to any later position has absolute value less than epsilon. Equivalently, every block of consecutive tail terms is small. This is the Cauchy criterion applied to the sequence of partial sums, since the sum of a block of terms is the difference of two partial sums. It decides convergence from the terms alone, without naming the sum.

## Why it matters

The criterion is the bridge between convergence and the size of the terms. It never mentions a candidate limit, so it can be applied when the sum is unknown, and it is the tool behind the comparison and ratio tests. In the reals it is also a completeness statement: the partial sums converge precisely because a Cauchy sequence in the reals converges. The same criterion characterises convergence in any complete space, which is why it reappears throughout analysis.

## Worked: a geometric tail

For a geometric series with ratio r of size less than one, any block of terms beginning at position m has absolute value at most the size of the first term of the block divided by one minus the size of r. As m grows, the first term of the block shrinks to zero, so the block bound can be made smaller than any epsilon. This is the Cauchy criterion in action for a series already known to converge, and it shows how the remainder of a geometric series is controlled by its first omitted term.

## Theorem (Cauchy criterion)

A sequence of real numbers converges if and only if it is Cauchy.

## Proof

Convergence implies Cauchy by the triangle inequality. For the converse, suppose $(x_n)$ is Cauchy. It is bounded: choose $N$ with $|x_n - x_N| < 1$ for $n \ge N$, then $|x_n| \le \max\{|x_1|, \ldots, |x_N|\} + 1$. By Bolzano–Weierstrass the bounded sequence has a convergent subsequence $x_{n_k} \to L$. Given $\varepsilon > 0$ choose $N$ with $|x_n - x_m| < \varepsilon/2$ for $m,n \ge N$, and choose $k$ with $n_k \ge N$ and $|x_{n_k} - L| < \varepsilon/2$. Then for $n \ge N$, $|x_n - L| \le |x_n - x_{n_k}| + |x_{n_k} - L| < \varepsilon$.

## Worked example

Show $x_n = \sum_{k=1}^{n} 2^{-k}$ converges without finding a closed form first.

**Step 1.** For $m > n$, $|x_m - x_n| = \sum_{k=n+1}^{m} 2^{-k} \le 2^{-n}$.

**Step 2.** Given $\varepsilon > 0$ take $N > \log_2(1/\varepsilon)$; then $|x_m - x_n| < \varepsilon$ for $m, n \ge N$.

**Step 3.** The sequence is Cauchy, hence convergent, and the limit is the supremum of the partial sums, namely $1$.

**Answer.** The series converges to $1$.

**Check.** $x_{10} = 1 - 2^{-10} = 0.999023$, within $2^{-10}$ of $1$ as the estimate predicts.

### Counterexample

In $\mathbb{Q}$ the criterion fails, which is the whole content of completeness. The truncations $x_n$ of $\sqrt{2}$ to $n$ decimals satisfy $|x_m - x_n| \le 10^{-\min(m,n)}$ and so form a Cauchy sequence, but no rational is its limit. The theorem is a statement about the ambient space, not about the sequence alone.
