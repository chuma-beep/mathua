# Countable and uncountable sets

Two sets have the same **cardinality** when there is a bijection between them. That definition is what makes infinite cardinalities comparable at all: the even integers and the integers are matched by \(n \mapsto 2n\), so they have the same size despite one being a proper subset of the other.

## Cardinality as a bijection

A set is **countable** when it is finite or in bijection with the natural numbers, which means its elements can be listed in a sequence that eventually reaches every one of them. The list is the witness; a bijection is the same information written as a function.

This is the first place where "same size" stops meaning "same number of elements". The bijection is the definition, and the proper-subset intuition is the thing the definition overrides.

## Countable sets

The integers are countable: list \(0, 1, -1, 2, -2, \dots\). The rational numbers are countable too, by listing the fractions by the sum of numerator and denominator, which walks the grid diagonally and reaches every fraction.

The algebraic numbers, roots of polynomials with integer coefficients, are countable, because there are countably many such polynomials and each has finitely many roots. The finite binary strings are countable: list them by length, then lexicographically within each length.

## Cantor's diagonal argument

The real numbers are not countable. Suppose the reals in \((0,1)\) could be listed as decimals \(0.d_{n1}d_{n2}\dots\). Build a number whose \(n\)-th digit differs from \(d_{nn}\); it differs from the \(n\)-th listed number at position \(n\), so it is not on the list, and the list was supposed to be complete.

The same argument shows that the power set of any set is larger than the set, and that the set of functions from the naturals to two values is uncountable. The pattern is always the same: assume a complete list, then build the object that escapes it.

## Theorem (the rationals are countable)

$\mathbb{Q}$ is countably infinite.

## Proof

It suffices to enumerate the positive rationals: write each as $p/q$ in lowest terms and list it when the pair $(p,q)$ appears in the diagonal enumeration of $\mathbb{N}\times\mathbb{N}$, where the anti-diagonal $s = p+q$ is listed with $p$ increasing. The index of $(p,q)$ in that enumeration is $f(p,q) = \frac{(p+q-1)(p+q)}{2} + p$. Every pair occurs exactly once, so the rationals receive a surjection from $\mathbb{N}$; deleting repetitions gives a bijection with an infinite subset of $\mathbb{N}$. Handling signs by interleaving positive and negative values and including $0$ first finishes the argument.

## Worked example

Find the position of $\frac{2}{1}$ in the diagonal enumeration.

**Step 1.** Set $p = 2$, $q = 1$, so $s = p+q = 3$.

**Step 2.** Evaluate $f(2,1) = \frac{2\cdot 3}{2} + 2 = 3 + 2 = 5$.

**Step 3.** Verify by listing: $\frac11$ (1), $\frac12$ (2), $\frac21$ (3), $\frac13$ (4), $\frac31$ (5). The fifth entry is indeed $\frac21$.

**Answer.** $\frac21$ is the fifth rational in the enumeration.

**Check.** The diagonal with $s=3$ holds $\frac12$ and $\frac21$ in positions 2 and 3, and the diagonal with $s=4$ begins at position 4, so no entry is missed or repeated.

### Common mistake

Assuming that a dense order forces uncountability. Between any two rationals there is another rational, yet the set is countable; density is about order, countability about the existence of an enumeration.
