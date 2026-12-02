# Mersenne numbers and primes

A Mersenne number has the form 2 to the n minus 1. When it is prime, it is tied to an even perfect number by Euclid's construction.

## Mersenne numbers

The nth Mersenne number is 2 to the n minus 1. Its binary form is a string of n ones. The sequence begins 3, 7, 15, 31 and 63.

## Primality of Mersenne numbers

If 2 to the n minus 1 is prime, then n itself must be prime. The converse fails: n equal to 11 is prime, but 2047 factors as 23 times 89. A primality test is still required.

## Residues of Mersenne numbers

Computing a Mersenne number modulo m is a short repeated-squaring calculation. The residue is often easier to find than the full number. It is also the first step in a Lucas-Lehmer test.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (a Mersenne number can be prime only at prime exponent)

If $2^{n}-1$ is prime then $n$ is prime.

## Proof

Suppose $n=ab$ with $a>1$ and $b>1$. Then, using the factorisation of $x^{b}-1$ at $x=2^{a}$,

$$2^{ab}-1=(2^{a})^{b}-1=(2^{a}-1)\bigl((2^{a})^{b-1}+(2^{a})^{b-2}+\cdots+1\bigr).$$

Both factors exceed $1$, since $a>1$ and $b>1$, so $2^{n}-1$ is composite. Contrapositively, primality of $2^{n}-1$ forces $n$ to have no nontrivial factorisation.

## Worked example

Test $n=11$.

**Step 1.** $11$ is prime, so the theorem does not rule out a prime result.

**Step 2.** Compute $2^{11}-1=2048-1=2047$.

**Step 3.** Factor: $2047=23\cdot 89$, since $23\cdot 89=2047$.

**Answer.** $M_{11}=2047$ is composite, so a prime exponent is necessary but not sufficient.

**Check.** $2047/23=89$ exactly, and both factors lie in $(1,2047)$; compare $M_{5}=31$ and $M_{7}=127$, which are prime, and $M_{2}=3$.

### Common mistake

Concluding from $2^{p}-1$ composite that $p$ is composite. The implication runs one way only: composite exponent forces composite Mersenne number, never the converse.
