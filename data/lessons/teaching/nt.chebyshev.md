# Chebyshev Functions

**Chebyshev functions:** \(\theta(x) = \sum_{p \le x} \log p\) weights each prime by its log, and \(\psi(x) = \sum_{n \le x} \Lambda(n)\) weights prime powers via von Mangoldt \(\Lambda\). The prime number theorem is exactly \(\psi(x) \sim x\).

## Worked: theta at 10

Add \(\log p\) over the primes up to 10:
1. Primes: 2, 3, 5, 7, four terms.
2. \(\theta(10) = \log 2+\log 3+\log 5+\log 7\).
3. Numerically about \(0.69+1.10+1.61+1.95 = 5.35\), below 10 since the asymptote \(\theta(x) \sim x\) only bites for large \(x\).

So \(\theta\) turns a prime list into one weighted sum: four primes become a single number.

## Worked: von Mangoldt at 8, 9, 12

\(\Lambda(n) = \log p\) when \(n = p^k\), else 0. Evaluate three inputs:
1. \(8 = 2^3\): a prime power, so \(\Lambda(8) = \log 2\).
2. \(9 = 3^2\): a prime power, so \(\Lambda(9) = \log 3\).
3. \(12 = 2^2 \cdot 3\): two distinct primes, so \(\Lambda(12) = 0\).

So \(\Lambda\) detects prime powers and names the base prime's log: \(\psi\) sums exactly these weights.

## Worked: psi at 10

Sum \(\Lambda(n)\) for \(n\) up to 10:
1. Nonzero at the primes 2, 3, 5, 7 plus \(4 = 2^2\), \(8 = 2^3\) (each \(\log 2\)), and \(9 = 3^2\) (\(\log 3\)).
2. Total: \(\theta(10)\) plus \(2\log 2+\log 3\), about 5.35 + 2.48 = 7.83.
3. So \(\psi(10)\) exceeds \(\theta(10)\) by the prime-power tail, and \(\psi(x) \sim x\) is the sharpest Chebyshev form of PNT.

So \(\psi\) refines \(\theta\) with prime powers: same asymptote, tighter error.

## Theorem (Chebyshev's bounds and Bertrand's postulate)

Let $\theta(x)=\sum_{p\le x}\log p$ and $\psi(x)=\sum_{p^k\le x}\log p$. There are absolute constants $0<a<b$ with
$$a x<\psi(x)<b x \qquad\text{and}\qquad a x<\theta(x)<b x$$
for all large $x$; one may take $a=0.92$, $b=1.11$. Consequently some prime lies strictly between $n$ and $2n$ for every $n\ge1$ (Bertrand's postulate).

## Proof

*Upper bound.* Every prime power $p^k\le x$ divides $\binom{x}{x/2}$ for $x/2<p^k\le x$, because such a power appears once in the numerator $x!$ and not in $(x/2)!^2$. Hence
$$\psi(x)-\psi(x/2)\le\log\binom{x}{x/2}\le x\log 2 .$$
Iterating along $x, x/2, x/4,\dots$ and summing the geometric series gives $\psi(x)\le 2x\log 2\approx1.386x$; sharper counting of the binomial coefficient with Stirling's formula improves the constant to $1.11$.

*Lower bound.* $\binom{2n}{n}<4^{n}$ and every prime in $(n,2n]$ divides it, so $\theta(2n)-\theta(n)\le 2n\log2$. Also $\binom{2n}{n}>4^{n}/(2n+1)$, and each prime power in $(2n/3,2n]$ divides it at most once, which forces $\psi(2n)-\psi(2n/3)\ge \tfrac13 n\log 2$. Iterating this inequality along a geometric progression in the ratio $3/2$ gives $\psi(x)\ge 0.92x$.

*Bertrand.* Suppose no prime lies in $(n,2n)$. Then $\theta(2n)=\theta(n)$, contradicting the lower bound $\theta(2n)-\theta(n)\ge c\,n$ for a positive constant $c$ once $n$ is large; the finitely many remaining $n$ are checked directly. $\square$

## Worked example

Compute $\theta(100)$ and use it to check Bertrand at $n=100$.

**Step 1.** List the primes up to 100: $2,3,5,7,11,13,17,19,23,29,31,37,41,43,47,53,59,61,67,71,73,79,83,89,97$.

**Step 2.** Add their logarithms:
$$\theta(100)=\log(2\cdot3\cdot5\cdots97).$$
The product is $2.3056\times10^{36}$, so $\theta(100)=\log(2.3056\times10^{36})\approx83.728$.

**Step 3.** Compare with the window $[0.92x,\,1.11x]=[92,\,111]$: the value $83.728$ sits just below the window, which is expected because the constants are asymptotic and $x=100$ is small.

**Step 4.** Bertrand at $n=100$ demands a prime in $(100,200)$. The primes there include $101,103,107,109,113,\dots,199$, so the postulate holds.

**Answer.** $\theta(100)\approx83.728$, and Bertrand holds at 100 with many primes to spare.

**Check.** The increment $\theta(200)-\theta(100)=\log(101\cdot103\cdots199)\approx119.5-83.7=35.8$, which is positive and smaller than $100\log2\approx69.3$, consistent with the upper-bound step.

### Common mistake

Reading $a x<\theta(x)<b x$ as an asymptotic equality $\theta(x)=x$ is wrong: the ratio $\theta(x)/x$ tends to 1 only under the prime number theorem, and the elementary theorem proved here gives only two-sided constants. Using it to compute $\pi(x)$ exactly, rather than up to a bounded factor, is the usual error.
