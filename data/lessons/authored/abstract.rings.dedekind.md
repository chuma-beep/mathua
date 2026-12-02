# Dedekind domains

Dedekind domains studies a Dedekind domain is an integrally closed Noetherian domain in which every nonzero ideal factors uniquely into primes. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Factorisation exponents

Factorisation exponents starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Unique factorisation

Unique factorisation carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Squaring the ideal

Squaring the ideal interprets the result and checks it against the definition. Compare with a second example and state what the answer means in dedekind domains.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Dedekind domains and unique factorisation of ideals)

An integral domain is Dedekind if it is Noetherian, integrally closed and every nonzero prime is maximal. In a Dedekind domain every nonzero ideal factors uniquely as a product of prime ideals.

## Proof

Localise at each maximal ideal; the localisation is a DVR because the ring is Noetherian and integrally closed of dimension one. Invertible ideals form a group under multiplication, and in a DVR the nonzero ideals are the powers of the maximal ideal. Globally, an ideal has finitely many prime factors because it is contained in finitely many maximal ideals in a Noetherian ring, and comparing localisations at each prime gives existence and uniqueness of the factorisation.

## Worked example

Factor the ideal $(6)$ in $\mathbb{Z}[\sqrt{-5}]$.

**Step 1.** The primes are $(2, 1+\sqrt{-5})$, $(3, 1+\sqrt{-5})$ and $(3, 1-\sqrt{-5})$.

**Step 2.** $(2) = \mathfrak{p}_2^2$ and $(3) = \mathfrak{p}_3 \mathfrak{q}_3$.

**Step 3.** So $(6) = \mathfrak{p}_2^2\mathfrak{p}_3\mathfrak{q}_3$.

**Answer.** The ideal factors into four prime ideals, restoring uniqueness at the level of ideals.

**Check.** The element $6$ has two distinct element factorisations, yet the ideal factorisation is unique, which is exactly how Dedekind domains repair the failure of unique factorisation of elements.

### Counterexample

The element $6$ above shows that a Dedekind domain need not be a UFD, so ideal factorisation does not give element factorisation. In $\mathbb{Z}[\sqrt{-5}]$ the two factorisations $2\cdot3$ and $(1+\sqrt{-5})(1-\sqrt{-5})$ are both genuine, and the class group is of order $2$, measuring the obstruction. Dedekind's theorem is about ideals, and reading it as a statement about elements is a category error.
