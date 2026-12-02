# Aliquot sums

The aliquot sum adds the proper divisors of a number. It separates numbers into perfect, abundant and deficient classes and begins the study of amicable pairs.

## Proper divisors

A proper divisor is a positive divisor smaller than the number. Summing them gives the aliquot sum s of n. The number itself is excluded, which is why a perfect number has s equal to n.

## Perfect, abundant and deficient

A number is perfect when its proper divisors sum to itself. It is abundant when the sum is larger and deficient when the sum is smaller. The comparison is always between s of n and n.

## The full divisor sum

The sum of all divisors is the aliquot sum plus the number. It is written sigma of n. Factoring n turns sigma into a product of geometric series, which is faster than listing every divisor.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (aliquot sums detect perfect, abundant and deficient numbers)

Let $s(n)=\sigma(n)-n$ be the sum of the proper divisors. Then $s(n)=n$ exactly when $n$ is perfect, $s(n)>n$ exactly when $n$ is abundant, and $s(n)<n$ exactly when $n$ is deficient.

## Proof

Every divisor of $n$ is either $n$ itself or a proper divisor, so $\sigma(n)=n+s(n)$ by splitting the divisor sum into those two parts. Comparing $s(n)$ with $n$ is therefore the same as comparing $\sigma(n)$ with $2n$, and the three cases are the definitions rewritten.

## Worked example

Classify $12$ and $16$.

**Step 1.** Divisors of $12$: $1,2,3,4,6,12$.

**Step 2.** Proper divisors sum to $1+2+3+4+6=16$.

**Step 3.** Compare: $16>12$.

**Answer.** $s(12)=16>12$, so $12$ is abundant; its abundance is $4$.

**Check.** $\sigma(12)=28=2\cdot 12+4$, agreeing with $s(12)=\sigma(12)-12=16$. For $16$ the proper divisors $1,2,4,8$ sum to $15<16$, so $16$ is deficient.

### Common mistake

Forgetting that $n$ is excluded. Using $\sigma$ directly and comparing with $2n$ is safe; comparing $\sigma(n)$ with $n$ makes every number look abundant.
