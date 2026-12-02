# Highly composite numbers

A highly composite number has more divisors than every smaller positive integer. These record-setters concentrate prime factors into small exponents.

## Divisor counts

The divisor count of n is the product of one more than each exponent in its prime factorisation. Factoring first is faster than testing every divisor. The count is also written tau of n.

## The highly composite test

A number is highly composite when its divisor count is strictly larger than the count of every smaller number. Equality with an earlier record is not enough. One must check every smaller positive integer.

## Finding the next record

Search upward from a bound and keep the first number whose divisor count beats all previous counts. The sequence begins 1, 2, 4, 6 and 12. The records become sparse as the numbers grow.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (exponents of a highly composite number never increase)

If $n=p_1^{a_1}\cdots p_k^{a_k}$ with $p_1<p_2<\cdots<p_k$ is highly composite, meaning $d(m)<d(n)$ for every $m<n$, then $a_1\ge a_2\ge\cdots\ge a_k$ and the primes are the first $k$ primes.

## Proof

If $a_i<a_{i+1}$ for some $i$, swapping the two exponents leaves $d(n)=\prod(a_j+1)$ unchanged, because the product only depends on the multiset of exponents, while the number itself shrinks: $p_i^{a_i}p_{i+1}^{a_{i+1}}$ becomes $p_i^{a_{i+1}}p_{i+1}^{a_i}$, which is smaller since $p_i<p_{i+1}$ and $a_{i+1}>a_i$. That gives a smaller number with the same divisor count, contradicting minimality. The same exchange argument with a missing prime $q<p_k$ replacing $p_k$ shows the primes must be the first $k$.

## Worked example

Show that $360$ beats every smaller number on divisor count.

**Step 1.** Factor $360=2^{3}\cdot 3^{2}\cdot 5$, exponents $3\ge 2\ge 1$, the first three primes.

**Step 2.** $d(360)=(3+1)(2+1)(1+1)=4\cdot 3\cdot 2=24$.

**Step 3.** The record holders below it: $120=2^{3}\cdot 3\cdot 5$ has $d=16$, $180=2^{2}\cdot 3^{2}\cdot 5$ has $d=18$, $240=2^{4}\cdot 3\cdot 5$ has $d=20$, $336=2^{4}\cdot 3\cdot 7$ has $d=20$.

**Answer.** No number below $360$ reaches $24$ divisors, so $360$ is highly composite.

**Check.** The exponent pattern is non-increasing, as the theorem requires; $720=2^{4}\cdot 3^{2}\cdot 5$ has $d=30$ and is the next record.

### Common mistake

Assuming the highly composite numbers are simply the smallest numbers with many divisors chosen greedily by multiplying by 2. The exponents must stay ordered, so $2^{4}\cdot 3\cdot 5=240$ beats $2^{3}\cdot 3^{2}\cdot 5=360$ in size but loses on divisor count; both are records at their own size.
