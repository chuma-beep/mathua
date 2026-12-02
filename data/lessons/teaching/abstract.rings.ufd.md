# Unique Factorization Domains

**UFD:** An integral domain where every nonzero non-unit factors into irreducibles, uniquely up to order and units. UFD is the precise sense in which "prime factorization works" and it can fail.

## Worked: 12 has three prime factors in Z

Factor 12 in the integers:
1. $12 = 2 \cdot 6 = 2 \cdot 2 \cdot 3$.
2. 2 and 3 are irreducible (hence prime) in $\mathbb Z$.
3. Three prime factors with multiplicity and any other factorization regroups these same primes.

So unique factorization means the multiset of irreducibles is an invariant of the number.

## Worked: 6 breaks in Z[√-5]

Factor 6 two ways in $\mathbb Z[\sqrt{-5}]$:
1. $6 = 2 \cdot 3$: both factors are irreducible (no proper factorization exists).
2. $6 = (1+\sqrt{-5})(1-\sqrt{-5})$: also irreducible, genuinely different (norms: $N(2) = 4$ vs $N(1\pm\sqrt{-5}) = 6$).
3. Two distinct factorizations: $\mathbb Z[\sqrt{-5}]$ is not a UFD.

So norms certify the break: same element, incompatible irreducible pieces.

## PID implies UFD

Every PID is a UFD (irreducible elements are prime once principal ideals give Bézout). $\mathbb Z$ and $F[x]$ inherit uniqueness from principality.

## Theorem (Unique factorisation in a UFD)

In a unique factorisation domain every nonzero nonunit is a product of irreducibles, and the factorisation is unique up to order and multiplication by units. Every UFD satisfies Gauss's lemma: a product of primitive polynomials is primitive.

## Proof

Existence: if some element admitted no factorisation into irreducibles, one could build an infinite strictly ascending chain of principal ideals $(a_1) \subsetneq (a_2) \subsetneq \cdots$, contradicting the ascending chain condition that a UFD satisfies. Uniqueness: if $p_1\cdots p_r = q_1\cdots q_s$ with all factors irreducible, then $p_1$ divides the right side, so by primality of irreducibles in a UFD it is associate to some $q_j$; cancel and induct. Gauss's lemma follows by reducing modulo a prime and using that a domain's polynomial ring over a field is a domain.

## Worked example

Factor $60$ and $x^2 - 1$ and check uniqueness.

**Step 1.** $60 = 2^2\cdot3\cdot5$, with the primes as irreducibles.

**Step 2.** $x^2 - 1 = (x-1)(x+1)$ over $\mathbb{Z}$.

**Step 3.** Any other factorisation differs only by units $\pm1$ and order.

**Answer.** Both factorisations are unique up to units and ordering.

**Check.** $60$ has four prime factors counted with multiplicity, and the two factors of $x^2-1$ are irreducible since neither has an integer root.

### Counterexample

Unique factorisation can fail, and $\mathbb{Z}[\sqrt{-5}]$ is the standard witness. There $6 = 2\cdot3 = (1 + \sqrt{-5})(1 - \sqrt{-5})$, and all four factors are irreducible: their norms are $4$, $9$, $6$ and $6$, and a nontrivial factor would need norm $2$ or $3$, which no element has since $a^2 + 5b^2$ represents neither. The two factorisations are genuinely different, so the ring is not a UFD.
