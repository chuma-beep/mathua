# Perfect, abundant and deficient numbers

Perfect numbers equal the sum of their proper divisors. Abundant and deficient numbers sit on either side, and the classification is a first exercise in divisor arithmetic.

## The classification

Compare the proper-divisor sum with the number. Equality gives perfect, a larger sum gives abundant and a smaller sum gives deficient. Every positive integer falls into exactly one class.

## Counting examples

The perfect numbers begin 6, 28 and 496. Abundant numbers begin 12, 18 and 20. Counting within a range is a matter of testing each candidate or using the known classification.

## The next perfect number

After a given bound, search upward for the first number whose proper divisors sum to itself. The search is finite for small bounds, and the perfect numbers grow quickly.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Euclid–Euler form of the even perfect numbers)

An even number $N$ is perfect, meaning $\sigma(N)=2N$, if and only if $N=2^{p-1}(2^{p}-1)$ where $2^{p}-1$ is prime.

## Proof

Suppose first that $N=2^{p-1}q$ with $q=2^{p}-1$ prime. Because $q$ is odd the two factors are coprime, and $\sigma$ is multiplicative, so

$$\sigma(N)=\sigma(2^{p-1})\sigma(q)=(2^{p}-1)(q+1)=(2^{p}-1)2^{p}=2N .$$

Conversely let $N=2^{k}m$ with $m$ odd and $k\ge 1$, and write $M=2^{k+1}-1$. Perfectness gives

$$2^{k+1}m=\sigma(N)=(2^{k+1}-1)\sigma(m)=M\sigma(m).$$

Since $\gcd(M,2^{k+1})=1$, $M\mid m$; say $m=Mc$. Then $\sigma(m)\ge m+1$ if $c>1$ (divisors $1,m$ and at least $c$) and the equation reads $2^{k+1}Mc=M\sigma(m)$, so $\sigma(m)=2^{k+1}c=m+c$. If $c>1$ then $m+c>m+1$, so $\sigma(m)>m+1$, which forces still another divisor — a contradiction, because the only divisors summing to $m+c$ are $1,m$ when $c=1$. Hence $c=1$, $m=M$, $\sigma(m)=m+1$, so $m$ is prime and $m=2^{k+1}-1$.

## Worked example

Check the claim on $N=28$.

**Step 1.** Factor $28=2^{2}\cdot 7$, so here $p=3$ and $2^{3}-1=7$ is prime.

**Step 2.** List the divisors: $1,2,4,7,14,28$.

**Step 3.** Add them: $1+2+4+7+14+28=56$.

**Answer.** $\sigma(28)=56=2\cdot 28$, so $28$ is perfect.

**Check.** The formula gives $\sigma=(2^{3}-1)(1+7)=7\cdot 8=56$, agreeing; the next perfect number is $2^{4}\cdot 31=496$ with $\sigma=31\cdot 32=992$.

### Common mistake

Reading the criterion backwards: $2^{p}-1$ prime is required, and $p$ prime is not enough. With $p=11$ the number $2^{10}\cdot 2047$ is not perfect because $2047=23\cdot 89$.
