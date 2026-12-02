# Normal approximation to the binomial

A binomial count can be approximated by a normal distribution when the expected number of successes and failures are both large enough. The approximation turns a sum of many trials into a familiar normal calculation.

## When a binomial looks normal

If $X$ is binomial with $n$ trials and success probability $p$, then

$$\mu = np, \qquad \sigma^2 = np(1-p).$$

The normal approximation is reasonable when $np$ and $n(1-p)$ are both at least about 10. Small expected counts produce a skewed distribution that a normal curve fits poorly.

## The continuity correction

A binomial count takes whole-number values, while a normal variable is continuous. To approximate $P(X \le k)$, use the boundary $k + 0.5$:

$$z = \frac{k + 0.5 - np}{\sqrt{np(1-p)}}.$$

For $P(X \ge k)$, use $k - 0.5$. The half-unit shift is the continuity correction.

## Accuracy of the approximation

The approximation improves as $n$ grows and as $p$ moves away from 0 and 1. It is weakest in the tails, where exact binomial probabilities can differ noticeably.

When an exact answer is required, compute the binomial sum directly. Use the normal approximation for speed and for the connection to the central limit theorem.

## Worked example

A fair coin is tossed 100 times. Use the normal approximation with a continuity correction to estimate \(P(X\le45)\), where \(X\) is the number of heads.

1. The mean is \(np=50\) and the variance is \(np(1-p)=25\), so \(\sigma=5\).
2. With the continuity correction the boundary is \(45.5\).
3. Standardising,
\[
z=\frac{45.5-50}{5}=-0.9.
\]
4. Hence
\[
P(X\le45)\approx\Phi(-0.9)\approx0.1841.
\]
5. The exact binomial sum is about \(0.1841\) as well, so the approximation is accurate to four decimal places here.

## Derivation

The binomial count is a sum of \(n\) independent Bernoulli variables, so the central limit theorem gives
\[
\frac{X-np}{\sqrt{np(1-p)}}\xrightarrow{d}N(0,1)
\]
as \(n\to\infty\). For a finite \(n\) the approximation is good when both \(np\) and \(n(1-p)\) are large. The continuity correction comes from the lattice: the event \(X\le k\) consists of the points up to \(k\), and the normal curve is integrated over the interval ending at the boundary between \(k\) and \(k+1\), which is \(k+0.5\). Omitting the half unit biases every estimate toward the mean, and the bias matters most when \(k\) is close to \(np\).

### Common mistake

The approximation is weakest in the tails. A \(z\)-value of 3 or more corresponds to a probability that the normal curve may overstate or understate substantially when \(n\) is moderate, so an exact binomial sum is preferable there.
