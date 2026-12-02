# Möbius Function and Inversion

**Möbius function:** For \(n\) factoring as \(p_1^{e_1}\) through \(p_k^{e_k}\), set \(\mu(n) = 0\) if any \(e_i\) exceeds 1, else \((-1)^k\). It is 1 at \(n = 1\), -1 at each prime, and 0 wherever a square divides \(n\).

## Worked: values at 6, 12, 30

Factor each input and count distinct primes:
1. \(6 = 2 \cdot 3\): two distinct primes and no square divides it, so \(\mu(6) = (-1)^2 = 1\).
2. \(12 = 2^2 \cdot 3\): the square \(2^2\) divides 12, so \(\mu(12) = 0\).
3. \(30 = 2 \cdot 3 \cdot 5\): three distinct primes, so \(\mu(30) = (-1)^3 = -1\).

So a squared prime forces 0, and otherwise the sign records whether the prime count is even or odd.

## Worked: divisor sum over 6

The identity \(\sum_{d \mid n} \mu(d) = 0\) holds for every \(n\) above 1. Check \(n = 6\) with divisors 1, 2, 3, 6:
1. \(\mu(1) = 1\), \(\mu(2) = -1\), \(\mu(3) = -1\), \(\mu(6) = 1\).
2. Add them: 1 - 1 - 1 + 1 = 0.
3. The plus and minus ones cancel exactly.

So the \(\mu\) values over a divisor lattice always telescope to 0 past \(n = 1\).

## Worked: inverting to phi at 6

Möbius inversion recovers \(\varphi\) via \(\varphi(n) = n \sum_{d \mid n} \mu(d)/d\). Take \(n = 6\):
1. The four terms are 1, -1/2, -1/3, 1/6.
2. Sum: 1 - 1/2 - 1/3 + 1/6 = 1/3.
3. Multiply by 6: the result is 2.

So \(\varphi(6) = 2\) (namely 1 and 5), extracted from \(\mu\) alone: inversion turns divisor data back into the totient.

## Theorem (the Möbius identity)

Define $\mu(1)=1$, $\mu(n)=0$ if $n$ is divisible by a square, and $\mu(n)=(-1)^r$ if $n$ is a product of $r$ distinct primes. Then
$$\sum_{d\mid n}\mu(d)=\begin{cases}1,&n=1,\\ 0,&n>1.\end{cases}$$

## Proof

For $n>1$ with $r$ distinct primes, the nonzero terms come from divisors built from subsets of those $r$ primes. A subset of size $j$ contributes $(-1)^j$, and there are $\binom rj$ of them, so the sum is $\sum_j\binom rj(-1)^j=(1-1)^r=0$ by the binomial theorem. For $n=1$ there is one divisor, $\mu(1)=1$.

## Worked example

**Step 1.** Divisors of 12: $1,2,3,4,6,12$.

**Step 2.** Values: $\mu(1)=1$, $\mu(2)=-1$, $\mu(3)=-1$, $\mu(4)=0$ (square), $\mu(6)=1$ (two primes), $\mu(12)=0$.

**Step 3.** Sum: $1-1-1+0+1+0=0$.

**Answer.** $\sum_{d\mid12}\mu(d)=0$.

**Check.** The binomial argument with $r=2$ gives $1-2+1=0$, which matches after discarding the two square-divisible divisors.

### Common mistake

Setting $\mu$ to zero only for perfect squares rather than every number divisible by a square. Here $\mu(12)=0$ because $4\mid12$, even though 12 is not a square.
