# Primary decomposition

Primary decomposition studies primary decomposition writes an ideal as an intersection of primary components. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The radical

The radical starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## The primary test

The primary test carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Minimal primes

Minimal primes interprets the result and checks it against the definition. Compare with a second example and state what the answer means in primary decomposition.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Primary decomposition over a Noetherian ring)

In a Noetherian ring every ideal is an intersection of finitely many primary ideals. The associated primes of the decomposition are determined by the ideal, and the minimal ones are exactly the primes minimal over the ideal.

## Proof

Existence follows by Noetherian induction: if $I$ is not primary, there are $a, b \notin I$ with $ab \in I$, and the ideals $(I : a)$ and $I + (a)$ strictly contain $I$; their intersection is $I$, and induction decomposes both. For uniqueness, localise at a prime $\mathfrak{p}$: the components with radical contained in $\mathfrak{p}$ survive, which identifies the minimal primes intrinsically. Primary ideals with radical $\mathfrak{p}$ can be recovered from the localisation at $\mathfrak{p}$.

## Worked example

Decompose $(6)$ in $\mathbb{Z}$.

**Step 1.** $(6) = (2) \cap (3)$.

**Step 2.** The ideals $(2)$ and $(3)$ are prime, hence primary.

**Step 3.** Their radicals are the minimal primes over $(6)$.

**Answer.** $(6) = (2) \cap (3)$ is a primary decomposition with associated primes $(2)$ and $(3)$.

**Check.** The intersection is exactly the multiples of $6$, and both components are prime, so the decomposition is minimal with no embedded primes.

### Counterexample

Primary decompositions need not be unique as lists of ideals. In $k[x,y]$ the ideal $(x^2, xy) = (x) \cap (x,y)^2$ can also be written $(x) \cap (x^2, y)$, and the second components differ although both are primary with radical $(x,y)$. Uniqueness holds for the associated primes and for the minimal components only, and $(x,y)$ here is embedded, which is where the ambiguity lives.
