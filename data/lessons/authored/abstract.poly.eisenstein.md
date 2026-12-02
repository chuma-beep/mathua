# Eisenstein's criterion

Eisenstein's criterion studies Eisenstein's criterion proves irreducibility from divisibility of the coefficients by a prime. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Prime divisibility

Prime divisibility starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Irreducibility

Irreducibility carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The constant term

The constant term interprets the result and checks it against the definition. Compare with a second example and state what the answer means in eisenstein's criterion.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Eisenstein and irreducibility at a prime)

Let $f = a_nx^n + \cdots + a_0 \in R[x]$ with $R$ a UFD and $p$ a prime element. If $p \nmid a_n$, $p \mid a_i$ for $i < n$ and $p^2 \nmid a_0$, then $f$ is irreducible in $F[x]$ where $F$ is the fraction field.

## Proof

Suppose $f = gh$ with positive degrees in $F[x]$; by Gauss's lemma take $g, h \in R[x]$. Reduce modulo $p$: $\bar f = \bar a_n x^n$, a nonzero monomial times a unit, since all the lower coefficients vanish. As $R/(p)$ is a domain, $\bar g$ and $\bar h$ are monomials, so both have zero constant term modulo $p$, meaning $p$ divides both $g(0)$ and $h(0)$, hence $p^2 \mid a_0$.

## Worked example

Show $x^3 - 3x^2 + 9x - 3$ is irreducible over $\mathbb{Q}$.

**Step 1.** Take $p = 3$: it divides $-3$, $9$ and $-3$.

**Step 2.** It does not divide the leading coefficient $1$, and $9 \nmid 3$.

**Step 3.** Eisenstein applies.

**Answer.** The polynomial is irreducible over $\mathbb{Q}$.

**Check.** It is irreducible over $\mathbb{Q}$ by the criterion and has no rational root, since the only candidates $\pm1, \pm3$ give nonzero values, which is consistent but not sufficient on its own in degree three.

### Counterexample

The criterion is not necessary, and its failure says nothing. The polynomial $x^2 + x + 1$ is irreducible over $\mathbb{Q}$, but at every prime $p$ either $p \nmid 1$ fails or the lower coefficient $1$ is not divisible by $p$; no prime satisfies the hypotheses. Irreducibility can hold for reasons Eisenstein cannot see, and the converse is false.
