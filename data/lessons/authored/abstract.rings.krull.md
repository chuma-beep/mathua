# Krull dimension

The Krull dimension is the supremum of lengths of chains of prime ideals. It measures the algebraic size of a ring.

## Definition

A chain of prime ideals has length equal to the number of strict inclusions, and the dimension is the supremum of those lengths.

## Examples

A field has dimension zero, the integers have dimension one, and \(k[x_1,\dots,x_n]\) has dimension \(n\).

## Local rings

In a Noetherian local ring the dimension is finite and bounded by the number of generators of the maximal ideal.

To check your understanding, build a chain, check the field and find the maximal ideal.

Krull dimension is the algebraic counterpart of geometric dimension.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Krull's principal ideal theorem)

Let $R$ be Noetherian and $x \in R$ neither a unit nor a zero divisor. Then every minimal prime ideal containing $x$ has height $1$: there is no prime strictly between $(0)$ and a minimal prime over $(x)$.

## Proof

Let $\mathfrak{p}$ be minimal over $x$. If a prime $\mathfrak{q} \subsetneq \mathfrak{p}$ existed, localising at $\mathfrak{p}$ reduces to the case of a local domain with maximal ideal $\mathfrak{p}$ and $x$ generating a $\mathfrak{p}$-primary ideal. The key step shows that the chain $\mathfrak{q} \subsetneq \mathfrak{p}$ would force $x$ to lie in a prime of smaller height, contradicting minimality; one proves $\mathfrak{p}$ has height exactly one by showing $\mathfrak{p}$ is the only prime containing $x$ and applying the dimension theory of the localisation $R_{\mathfrak p}$, where $\sqrt{(x)}$ is maximal.

## Worked example

Apply the theorem to $k[x,y]/(xy)$.

**Step 1.** The ring is Noetherian as a quotient of a Noetherian ring.

**Step 2.** The element $x$ lies in the minimal primes $(x)$ and $(y)$.

**Step 3.** Each of these has height $1$, and no prime sits strictly between $(0)$ and $(x)$.

**Answer.** Both minimal primes over $x$ have height $1$, as the theorem predicts.

**Check.** The ring has two components meeting at the origin, and each component contributes one height-one prime, matching the geometric picture.

### Counterexample

The theorem is false without Noetherianity. In the ring of algebraic integers of an infinite algebraic extension, an element can lie in a chain of primes of length greater than one despite generating a principal ideal, because the height of a prime over $(x)$ is not bounded by the number of generators. Krull's theorem is a genuine Noetherian phenomenon, and dropping the hypothesis removes the bound.
