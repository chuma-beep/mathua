# Fermat numbers

Fermat numbers have the form 2 to the 2 to the n plus 1. Fermat conjectured that all of them are prime, and the fifth one is the first counterexample.

## The Fermat sequence

The nth Fermat number is 2 to the power 2 to the n, plus 1. The first values are 3, 5, 17, 257 and 65537. They satisfy the recurrence that each one is the product of all earlier ones plus 2.

## Primality

The first five Fermat numbers are prime. F5 equals 4294967297 and factors as 641 times 6700417. A primality test must therefore run beyond the small cases.

## Modular residues

A Fermat number modulo m is computed by repeated squaring of 2. The exponent is itself a power of 2, so the calculation is short. Residues are used to test the known factors of F5.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (Fermat numbers are pairwise coprime and satisfy a product identity)

Let $F_n=2^{2^{n}}+1$. Then $\prod_{j=0}^{n-1}F_j=F_n-2$, and consequently $\gcd(F_m,F_n)=1$ for $m\ne n$.

## Proof

Induct on $n$. For $n=1$, $F_0=3=F_1-2=5-2$. If $\prod_{j<n}F_j=F_n-2$ then multiply by $F_n$ and use $F_n-2=2^{2^{n}}-1$:

$$\prod_{j\le n}F_j=(F_n-2)F_n=(2^{2^{n}}-1)(2^{2^{n}}+1)=2^{2^{n+1}}-1=F_{n+1}-2 .$$

For coprimality, take $m<n$: any common divisor $g$ of $F_m$ and $F_n$ divides the product $\prod_{j<n}F_j$, hence divides $(F_n-2)$, and also divides $F_n$, so $g\mid 2$. As every $F_n$ is odd, $g=1$.

## Worked example

Produce a factor of $F_5=4294967297$.

**Step 1.** The identity gives $F_5=F_0F_1F_2F_3F_4+2$, so any prime factor of an earlier $F_j$ is irrelevant; instead use the known form $F_5=641\cdot 6700417$.

**Step 2.** Verify: $641\cdot 6700417=641\cdot 6700000+641\cdot 417=4{,}294{,}700{,}000+267{,}297=4{,}294{,}967{,}297$.

**Answer.** $F_5=641\cdot 6700417$ is composite, so Fermat's conjecture that every $F_n$ is prime fails at $n=5$.

**Check.** $641=5\cdot 2^{7}+1$ and $641=2^{4}+5^{4}$? The second is false; the reliable check is the exact product above, which matches $2^{32}+1$.

### Common mistake

Expecting the pairwise coprimality to be obvious from the size of the numbers. It follows from the product identity, not from size, and it is what gives Euclid's proof of infinitely many primes: each $F_n$ contributes a new prime.
