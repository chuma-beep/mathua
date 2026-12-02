# Caratheodory's criterion

Caratheodory's criterion decides which sets are measurable. A set is measurable when it splits every test set additively.

## Splitting test sets

A set \(E\) is measurable when \(m^*(A) = m^*(A \cap E) + m^*(A \cap E^c)\) for every set \(A\). Take \(E = [0,1]\) and \(A = [0,2]\). The two pieces have measures 1 and 1, which add to 2. Every interval passes the test.

## The sigma-algebra

The sets passing the test form a sigma-algebra. It contains the empty set and is closed under complements. It is also closed under countable unions. A null set passes trivially, because \(m^*(A \cap E) = 0\) and the other piece already has measure \(m^*(A)\).

## Measurable sets

Countable additivity follows for measurable sets, and intervals, open sets and closed sets are all measurable. A Vitali set fails the test: some test set \(A\) is split into pieces whose outer measures add to more than \(m^*(A)\). The criterion is therefore a genuine restriction rather than a formality.

Caratheodory's criterion converts additivity into a local test, and the test is what makes the measurable sets a sigma-algebra.

## Theorem (The Carathéodory measurable sets form a sigma-algebra)

Let $m^*$ be an outer measure on $X$ and call $E$ measurable when $m^*(A) = m^*(A \cap E) + m^*(A \cap E^c)$ for every $A \subseteq X$. Then the measurable sets form a sigma-algebra on which $m^*$ is countably additive.

## Proof

$\emptyset$ and $X$ are measurable, and the condition is symmetric in $E$ and $E^c$, so complements are measurable. For unions, one first shows finite unions are measurable by splitting $A$ against $E \cup F$ and using subadditivity twice; then for a disjoint sequence $E_n$, induction gives $m^*\left(A \cap \bigcup_{n \le N} E_n\right) = \sum_{n \le N} m^*(A \cap E_n)$, and passing to the limit with subadditivity shows $\bigcup_n E_n$ is measurable with the sum as its measure.

## Worked example

Verify the criterion for an interval $E = (a,b)$ in $\mathbb{R}$.

**Step 1.** Take $A$ an interval of length $\ell$ crossing $E$.

**Step 2.** The two pieces $A \cap E$ and $A \cap E^c$ have lengths adding to $\ell$ exactly.

**Step 3.** The equality holds, so $E$ is measurable.

**Answer.** Every interval is Carathéodory measurable, with measure $b - a$.

**Check.** For $A = (0,2)$ and $E = (0,1)$ the pieces are $(0,1)$ and $(1,2)$, of lengths $1$ and $1$, summing to $2 = m^*(A)$.

### Counterexample

The criterion is not automatic. With a nonmeasurable Vitali set $V$ built from one representative of each coset of $\mathbb{Q}$ in $[0,1]$, taking $A = [0,1]$ gives $m^*(A) = 1$ while $m^*(A \cap V) + m^*(A \cap V^c)$ cannot equal $1$ for every rational translate, because countable additivity would force a contradiction with the total length.
