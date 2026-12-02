# Goldbach partitions

A Goldbach partition writes an even number as a sum of two primes. Counting these partitions is a concrete way to explore the additive structure of primes.

## The partition definition

For an even n, a Goldbach partition is an unordered pair of primes p and q with p plus q equal to n. The order of the two primes does not create a second partition. The count is therefore the number of pairs with p at most q.

## Smallest and largest

The smallest prime in a partition is the first p that works as p increases. The largest is the last q in the ordered list. Either end can be read from the list of valid pairs.

## Counting unordered pairs

Enumerate p from 2 to n divided by 2. Keep p when both p and n minus p are prime. Each surviving p gives exactly one unordered partition.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (Goldbach's conjecture in the verified range)

Every even integer $n>2$ is a sum of two primes; the claim is verified computationally far beyond any feasible hand-checked range but has no proof, and the ternary version (every odd number $>5$ is a sum of three primes) is a theorem of Helfgott.

## Proof

There is no proof of the binary statement. What can be proved is weaker: Vinogradov's theorem gives the ternary statement for all sufficiently large odd $n$, and the parity obstruction explains why no elementary sieve resolves the binary case: a sieve cannot distinguish two primes from one prime and one almost-prime, because the residues that survive sieving do not encode the primality of both summands.

## Worked example

Count the representations of 100 as a sum of two primes.

**Step 1.** List primes below 100: $2,3,5,\dots,97$.

**Step 2.** Pair each $p\le50$ with $100-p$ and test: $3+97$, $11+89$, $17+83$, $29+71$, $41+59$, $47+53$.

**Step 3.** Exclude $p=2$: $98$ is not prime.

**Answer.** Six representations, all with both parts prime.

**Check.** $3+97=100$, $11+89=100$, $17+83=100$, $29+71=100$, $41+59=100$, $47+53=100$, and every part is in the prime list.

### Common mistake

Reading a large verified range as a proof, or counting $p$ and $100-p$ twice: the pairs are unordered, so only $p\le50$ should be tested.
