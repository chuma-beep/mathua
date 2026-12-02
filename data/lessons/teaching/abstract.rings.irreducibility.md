# Irreducible polynomials

## What Irreducible Means

A nonconstant polynomial is irreducible when it factors only through a unit and a constant multiple of itself.

Over a field the degree of a factor must be strictly smaller.

An irreducible polynomial generates a maximal ideal, so the quotient is a field.

## Counting over Finite Fields

The number of monic irreducibles of degree n over a field with p elements follows a divisor formula.

For small n the count can be checked by listing candidates.

A quadratic is irreducible exactly when it has no root in the field.

## Testing a Candidate

The polynomial x squared plus one is irreducible over the reals and reducible over the complex numbers.

Over a finite field its status depends on whether minus one is a square.

A single root test settles the quadratic case without counting the whole family.

For a quadratic over a finite field, substitute every element or use the quadratic residue test. For higher degree, a root rules out irreducibility but a missing root does not prove it. State which test you are using before concluding.

## Theorem (Eisenstein's criterion)

Let $f = a_n x^n + \cdots + a_0 \in \mathbb{Z}[x]$ and $p$ a prime with $p \nmid a_n$, $p \mid a_i$ for $i < n$ and $p^2 \nmid a_0$. Then $f$ is irreducible over $\mathbb{Q}$.

## Proof

Suppose $f = gh$ with $g, h \in \mathbb{Z}[x]$ by Gauss's lemma, of positive degrees. Reducing modulo $p$ gives $\bar f = \bar a_n x^n$ with $\bar a_n \ne 0$, since all lower coefficients vanish mod $p$. So $\bar g\bar h = \bar a_n x^n$, and $\mathbb{Z}_p[x]$ is a domain, so $\bar g$ and $\bar h$ are monomials, each with zero constant term. Therefore $p \mid g(0)$ and $p \mid h(0)$, so $p^2 \mid g(0)h(0) = a_0$, contradicting the hypothesis.

## Worked example

Show $x^5 - 6x + 3$ is irreducible over $\mathbb{Q}$.

**Step 1.** Take $p = 3$: it divides $6$ and $3$, and does not divide the leading coefficient $1$.

**Step 2.** $p^2 = 9$ does not divide $3$.

**Step 3.** Eisenstein applies.

**Answer.** The polynomial is irreducible over $\mathbb{Q}$.

**Check.** A rational root would have to be $\pm1$ or $\pm3$: $f(1) = -2$, $f(-1) = 8$, $f(3) = 228$, $f(-3) = -228$, none zero, consistent with irreducibility.

### Counterexample

The criterion is sufficient but not necessary, and reading it backwards gives false negatives. The polynomial $x^2 + 1$ is irreducible over $\mathbb{Q}$, but no prime satisfies Eisenstein: for $p$ to divide the constant term $1$ is impossible. Irreducibility has other sources, and the failure of Eisenstein at every prime says nothing.
