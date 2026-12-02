# Twin primes

Twin primes are pairs of primes that differ by 2. Their distribution is one of the oldest open problems in number theory.

## Twin pairs

A twin-prime pair has the form p and p plus 2, with both numbers prime. The first pairs are 3 and 5, 5 and 7, 11 and 13 and 17 and 19. The gap between the primes is always 2.

## Searching upward

To find the first pair above a bound, test successive candidates p and p plus 2. The first p that makes both prime is the answer. The search is finite but the bound should stay small enough to check by hand.

## Testing a candidate

A single number is the smaller member of a twin pair exactly when both it and the number two larger are prime. Primality of both numbers is the whole test. A prime gap larger than 2 rules the candidate out.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (twin primes: what is known)

There are infinitely many prime pairs $(p,p+2)$ is an open problem; what is known is that the sum of reciprocals of twin primes converges (Brun), and that there are infinitely many pairs of primes differing by at most 246 (Maynard, Polymath).

## Proof

Brun's argument: the sieve bound $\#\{n\le x: n,n+2\text{ both prime}\}\le Cx/(\log x)^2$ makes the reciprocal sum comparable to $\sum 1/(k(\log k)^2)$, which converges. The bound comes from sieving the two linear forms simultaneously and estimating the surviving residue classes; a single-form sieve cannot do this, which is why the method gives a density but not infinitude.

## Worked example

Find the twin pairs below 50.

**Step 1.** Test $p$ and $p+2$ for each prime $p\le47$: $(3,5)$, $(5,7)$, $(11,13)$, $(17,19)$, $(29,31)$, $(41,43)$.

**Step 2.** Note that $(2,4)$ fails because 4 is not prime, and $(47,49)$ fails because $49=7^2$.

**Answer.** Six twin pairs below 50.

**Check.** Each pair differs by 2 and both entries are prime; the next pair begins at 59.

### Common mistake

Concluding infinitude from a growing list, or noting that both members are odd (they must be, since one of three consecutive odd numbers is divisible by 3, which is why $(3,5)$ is the only pair involving 3).
