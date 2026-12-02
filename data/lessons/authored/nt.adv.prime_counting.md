# The prime-counting function

The prime-counting function pi of x counts the primes at most x. It turns questions about individual primes into questions about a sequence of counts.

## The counting function

pi of x is the number of primes p with p at most x. For small x it is found by listing the primes. Its growth is the subject of the prime number theorem.

## The nth prime

The inverse view asks for the nth prime. Listing primes in order and taking the nth entry answers it for small n. The nth prime grows roughly like n log n.

## Intervals

The number of primes between a and b is pi of b minus pi of a minus 1, or a direct count in the inclusive interval. Interval questions test the definition rather than a formula.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (the prime counting function)

With $\pi(x)=\#\{p\le x\}$, the prime number theorem states $\pi(x)\sim x/\ln x$, meaning $\pi(x)\ln x/x\to1$. Elementary bounds in both directions exist: $2^{\pi(x)}\ge x$ forces $\pi(x)\ge\log_2 x$, and Chebyshev's estimates give constants $c_1x/\ln x\le\pi(x)\le c_2x/\ln x$.

## Proof

The lower bound: every integer $n\le x$ factors into primes $\le x$, and each prime contributes an exponent at most $\log_2 x$, so $x\le\prod_{p\le x}2^{\log_2 x}=2^{\pi(x)\log_2 x}$, giving $2^{\pi(x)}\ge x$ after dividing the exponent count, that is $\pi(x)\ge\log_2 x$.

Chebyshev's argument uses the central binomial coefficient $\binom{2n}{n}<4^n$ and the fact that every prime $n<p\le2n$ divides it, giving $\pi(2n)-\pi(n)\le 2n\ln2/\ln n$, which integrates to the upper constant; the lower constant comes from bounding $\binom{2n}{n}$ below by primes in $(n,2n]$ and iterating.

## Worked example

Compare $\pi(100)$ with the asymptotic estimate.

**Step 1.** Sieve to 100 and count: 25 primes.

**Step 2.** $x/\ln x=100/4.60517\approx21.7$.

**Step 3.** The logarithmic integral $\mathrm{li}(100)\approx30.1$.

**Answer.** $\pi(100)=25$, between $21.7$ and $30.1$, and much closer to the truth than either.

**Check.** $\pi(1000)=168$ against $1000/6.90776\approx144.8$ and $\mathrm{li}(1000)\approx177.6$; the ratio $\pi(x)\ln x/x$ moves from $1.15$ at 100 to $1.16$ at 1000, tending to 1.

### Common mistake

Treating $x/\ln x$ as an exact formula rather than an asymptotic, or comparing $\pi(x)$ with $x/\ln 10$ by using the wrong logarithm base.
