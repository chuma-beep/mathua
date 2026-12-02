# Fundamental Theorem of Arithmetic

## Prime Factorisation

The fundamental theorem of arithmetic says that every integer greater than one factors into primes, and the factorisation is unique apart from the order of the factors. This turns the primes into the multiplicative building blocks of the integers. A proof uses the Euclidean algorithm and the fact that a prime dividing a product must divide one of its factors.

## Uniqueness

The uniqueness half is the part that needs work. If a number had two prime factorisations, cancel common primes and use Euclid's lemma to derive a contradiction. The same argument shows that the exponent of each prime in a factorisation is determined by the number, so expressions such as two cubed times three squared describe exactly one integer.

## Counting Factors

Once the prime factorisation is known, every multiplicative question about the number can be read from its exponents. A divisor chooses an exponent between zero and the exponent in the factorisation for each prime. That is why the number of divisors is a product of one plus each exponent, and why the sum of divisors is a product of geometric series.

## Theorem (fundamental theorem of arithmetic)

Every integer $n\ge 2$ is a product of primes, and the multiset of primes is unique.

## Proof

Existence by strong induction: if $n$ is prime it is its own product; otherwise $n=ab$ with $1<a,b<n$, and both factors are products of primes by the induction hypothesis. Uniqueness: suppose $p_1\cdots p_r=q_1\cdots q_s$ with all factors prime. Then $p_1$ divides the right-hand product, so by Euclid's lemma $p_1$ equals some $q_j$; cancel it and repeat, which matches the factors one by one.

## Worked example

**Step 1.** Factor $360$: $360 = 36\cdot 10 = (2^2\cdot 3^2)(2\cdot 5)$.

**Step 2.** Collect exponents: $360 = 2^3\cdot 3^2\cdot 5$.

**Step 3.** Check the count of divisors from the exponents: $(3+1)(2+1)(1+1)=24$.

**Answer.** $360 = 2^3\cdot3^2\cdot5$.

**Check.** $8\cdot 9\cdot 5 = 360$, and no further prime divides any exponent.

### Common mistake

Stopping at a composite factor, such as writing $360 = 36\cdot 10$ as if it were a prime factorization, which breaks both uniqueness and any divisor count read from it.
