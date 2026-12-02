# Countable Sets

**Countable:** a set is countable when it is finite or can be listed as a sequence, so that every element appears at some position and no element is left out.

## Listing a set

A set is countable when it is finite or can be put into a one-to-one correspondence with the natural numbers. The list is the whole content of countability: each element is assigned a position, and the assignment can be read backwards to recover the element. The integers are countable by listing zero, then one, then minus one, then two, then minus two, weaving the two directions together. A single explicit listing is enough to prove a set countable.

## Closure properties

Countable sets behave well under the usual constructions. Every subset of a countable set is countable, and the product of two countable sets is countable by walking the grid of pairs along its diagonals. A countable union of countable sets is countable by the same diagonal sweep, and this extends to any finite number of factors. These closure properties are the practical tools: they let a complicated set be shown countable by expressing it as a countable union of simple pieces.

## The algebraic numbers

An algebraic number is a root of a polynomial with integer coefficients. To show the algebraic numbers are countable, group the polynomials by degree and by the size of their coefficients. For each fixed degree and coefficient bound there are finitely many polynomials, and each has finitely many roots, so each group is finite. The groups are indexed by pairs of natural numbers, so the whole collection is a countable union of finite sets and hence countable. The transcendental numbers are what remains of the reals.

## Theorem (Countable union of countable sets)

A countable union of countable sets is countable.

## Proof

It is enough to show $\mathbb{N} \times \mathbb{N}$ is countable, since a surjection from $\mathbb{N}$ onto each member of a countable family, composed with an enumeration of the family, gives a surjection $\mathbb{N} \times \mathbb{N} \to \bigcup_i A_i$. Enumerate the pairs by diagonals: list $(m,n)$ in order of $m+n$, and within a diagonal in order of $m$. Every diagonal is finite, so every pair appears at a finite position, and the position of $(m,n)$ is $\frac{(m+n)(m+n+1)}{2} + m + 1$, a bijection $\mathbb{N}^2 \to \mathbb{N}$.

## Worked example

Show $\mathbb{Q}$ is countable.

**Step 1.** Every positive rational is $p/q$ with $p,q \in \mathbb{N}$, so $\mathbb{Q}^+$ is a subset of the image of $\mathbb{N}^2$.

**Step 2.** The diagonal enumeration of $\mathbb{N}^2$ lists $(1,1),(1,2),(2,1),(1,3),(2,2),(3,1),\ldots$, giving an enumeration of $\mathbb{Q}^+$ after duplicates are dropped.

**Step 3.** Adjoin $0$ and the negatives by interleaving.

**Answer.** $\mathbb{Q}$ is the union of three countable sets, hence countable.

**Check.** The position of $3/4$ comes from $(3,4)$: $\frac{49}{2} + 4 = 28$, and the enumeration reaches it long before any diagonal limit, which is what "countable" requires.

### Counterexample

Countability does not survive taking power sets or function spaces. The set $\mathbb{N}^{\mathbb{N}}$ of all sequences of naturals is uncountable: if $s^{(1)}, s^{(2)}, \ldots$ enumerated it, the sequence $d(n) = s^{(n)}(n) + 1$ would differ from $s^{(n)}$ at position $n$, so it is missing from the list. The set of finite subsets of $\mathbb{N}$ is countable, and this contrast shows the line is drawn at finite support.
