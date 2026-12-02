# Baire's Category Theorem

**Baire category theorem:** a complete metric space cannot be written as a countable union of nowhere dense sets, so it is of the second category in itself.

## Nowhere dense and meagre

A set is nowhere dense when the closure of its interior is empty, so it is small in the sense that it cannot fill up any ball. A set is meagre, or of the first category, when it is a countable union of nowhere dense sets. The Baire category theorem says that a complete metric space is not meagre in itself: it cannot be covered by countably many nowhere dense sets. The theorem is an existence statement in disguise, because if a space cannot be meagre, then any countable union of closed sets with empty interior must fail to be the whole space.

## The nested-ball proof

The proof assumes a countable cover by nowhere dense sets and builds nested closed balls, each chosen to avoid the previous set entirely and with radius halved. The balls are nested with radii shrinking to zero, so in a complete space their intersection is a single point by the nested ball property. That point lies in no set of the cover, contradicting the assumption that the cover is everything. The trick is to use completeness exactly where shrinking closed balls guarantee a common point.

## Consequences

The theorem shows that the reals cannot be a countable union of nowhere dense sets, and it proves the existence of functions that are continuous nowhere, since the functions continuous at some point form a meagre set while the whole space of functions is complete. It is also the standard tool for proving that the pointwise limit of continuous functions has a point of continuity, and for showing that various sets defined by generic behaviour are dense. Each use converts the impossibility of a meagre cover into a positive existence result.

## Theorem (Baire category theorem)

A complete metric space is not the union of countably many nowhere dense sets.

## Proof

Let $F_n$ be closed with empty interior and suppose $X = \bigcup_n F_n$. Build nested closed balls $B(x_n, r_n)$ with $r_n < 1/n$ and $B(x_n, r_n) \cap F_n = \emptyset$: given $B(x_{n-1}, r_{n-1})$, its interior is nonempty and $F_n$ has empty interior, so choose $x_n$ in the interior outside $F_n$ and $r_n$ small enough that the ball misses $F_n$ and lies inside the previous one. The balls are nested with radii to zero, so by completeness their intersection contains a point $x$. Since $x \in B(x_n, r_n)$ and that ball misses $F_n$, we have $x \notin F_n$ for every $n$, contradicting the assumed cover.

## Worked example

Use Baire to show $\mathbb{R}$ is uncountable.

**Step 1.** If $\mathbb{R} = \{x_1, x_2, \ldots\}$, each singleton $\{x_n\}$ is closed with empty interior.

**Step 2.** That would express $\mathbb{R}$ as a countable union of nowhere dense sets.

**Step 3.** Baire's theorem forbids this, so no such enumeration exists.

**Answer.** $\mathbb{R}$ is uncountable, with a proof independent of the diagonal argument.

**Check.** Single points are nowhere dense because their closure is themselves and their interior is empty, which is exactly the hypothesis the theorem needs.

### Counterexample

Completeness is essential, and the rationals show it. $\mathbb{Q}$ is a countable union of singletons $\{q_n\}$, each closed in $\mathbb{Q}$ with empty interior, so $\mathbb{Q}$ is meagre in itself. The same cover exists in $\mathbb{R}$ but does not cover it, which is the whole content of the theorem.
