# The Extended Real Line

**Extended real line:** the real numbers together with two extra symbols, plus and minus infinity, ordered so that every real lies between them and every set has a supremum and an infimum.

## Adjoining two symbols

The extended real line adds plus infinity and minus infinity to the reals. The order is extended so that minus infinity is below every real and plus infinity is above every real. The arithmetic is only partly extended: adding a real to plus infinity gives plus infinity, and multiplying plus infinity by a positive real keeps the sign, but expressions such as plus infinity minus plus infinity and zero times infinity are left undefined. The two symbols are order objects first and algebraic objects second.

## Order completeness

In the extended line every subset has a supremum and an infimum. A set that is bounded above has its ordinary real supremum; a set that is unbounded above has plus infinity as its supremum, and an unbounded-below set has minus infinity. The empty set is given supremum minus infinity and infimum plus infinity by convention. This convention is what lets theorems about suprema be stated without a separate unbounded case, at the price of allowing an infinite value.

## Where it is used

Limits of sequences are often written in the extended line: a sequence increasing without bound is said to converge to plus infinity, and the convention lets the limit notation cover divergence to an endpoint. Measures of sets are values in the extended nonnegative line, so an unbounded set may have infinite measure. In each case the extended symbol is a convenience that replaces a case distinction with a single extended equation, and the undefined combinations mark the places where that convenience stops.

## Theorem (Completeness of the extended reals)

In $\overline{\mathbb{R}} = \mathbb{R} \cup \{-\infty, +\infty\}$ ordered by $-\infty < x < +\infty$ for every real $x$, every subset has a least upper bound.

## Proof

Let $S \subseteq \overline{\mathbb{R}}$. If $S = \emptyset$ then every element of $\overline{\mathbb{R}}$ is an upper bound, and the least is $-\infty$. If $S$ contains $+\infty$ then $+\infty$ is the only upper bound and it is the least. Otherwise $S \subseteq \mathbb{R} \cup \{-\infty\}$. If $S$ is bounded above in $\mathbb{R}$ then the real supremum exists by order completeness and is the least upper bound in $\overline{\mathbb{R}}$. If not, $+\infty$ is again the least upper bound.

## Worked example

Compute $\sup$ and $\inf$ of $S = \mathbb{N}$ in $\overline{\mathbb{R}}$.

**Step 1.** $\mathbb{N}$ is nonempty and has no real upper bound, by the Archimedean property read contrapositively.

**Step 2.** So the only upper bound is $+\infty$, and $\sup S = +\infty$.

**Step 3.** The least element of $\mathbb{N}$ is $1$, so $\inf S = 1$.

**Answer.** $\sup \mathbb{N} = +\infty$, $\inf \mathbb{N} = 1$.

**Check.** Every real $x$ fails to bound $\mathbb{N}$ since some $n > x$, so no real number can be the supremum.

### Counterexample

The price of adjoining the infinities is that the order becomes complete while the arithmetic stops being total. The expression $(+\infty) + (-\infty)$ has no value: taking $a_n = n$ and $b_n = -n$, both $a_n + b_n = 0$ and the rearrangement $a_n + (b_n + 1) = 1$ are limits of the same pair of extended values, so no single sum is forced. Similarly $\sup \emptyset = -\infty$ while $\inf \emptyset = +\infty$, which is why many texts exclude the empty set from supremum statements.
