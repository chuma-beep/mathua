# Dedekind cuts

A Dedekind cut is a way to build a real number out of rationals alone. It is a partition of the rationals into a lower set and an upper set, with the lower set closed downward and carrying no greatest element.

The construction matters because it fills the gaps that the rationals leave. The cut for \(\sqrt{2}\) is the set of rationals whose square is less than two. That set is a number even though no rational sits at its edge.

## Cuts of the rationals

Write \(A\) for the lower set. The cut for \(\sqrt{2}\) contains 1.4, since \(1.4^2 = 1.96 < 2\). It excludes 1.5, since \(2.25 > 2\). Every rational below a member is a member, and no member is greatest, because a rational just below \(\sqrt{2}\) always has a larger rational still below it.

## Completeness from cuts

A set of cuts that is bounded above has a least upper bound, namely the union of its lower sets. The cuts \(A_n\) for \(1 - 1/n\) have union the cut for 1, which is their supremum. This is the completeness property that the rationals lack.

## Comparing constructions

Cuts and Cauchy sequences both complete the rationals, and the resulting ordered fields are isomorphic. Addition of cuts is defined by adding lower sets, so the cut for \(\sqrt{2}\) added to itself gives the cut for \(2\sqrt{2}\). The cut construction keeps the order visible at every step.

A cut turns a gap into an object, and the union of cuts supplies the least upper bound that the rationals cannot produce.

## Theorem (Dedekind cuts complete the rationals)

Call $A \subseteq \mathbb{Q}$ a cut when $A$ is nonempty, $A \neq \mathbb{Q}$, $A$ is closed downward, and $A$ has no greatest element. Order cuts by inclusion. Then every nonempty family of cuts bounded above has a least upper bound, given by the union.

## Proof

Let $\mathcal{F}$ be such a family and $B$ a cut bounding every $A \in \mathcal{F}$. Put $U = \bigcup \mathcal{F}$. It is nonempty because some $A$ is. It is not all of $\mathbb{Q}$ because $U \subseteq B$ and $B \neq \mathbb{Q}$. It is closed downward: if $q \in U$ then $q \in A$ for some $A$, so every $r < q$ lies in that same $A \subseteq U$. It has no greatest element, for the same reason applied inside $A$. So $U$ is a cut; it contains every $A \in \mathcal{F}$, so it is an upper bound; and any upper bound $C$ contains each $A$, hence contains their union, so $U \subseteq C$. Thus $U$ is the least upper bound. Addition is defined by $A + B = \{a + b\}$ and multiplication by cases on sign, under which the cuts form a field.

## Worked example

Build $\sqrt{2}$ as a cut and check it is not rational.

**Step 1.** Let $A = \{q \in \mathbb{Q} : q < 0\} \cup \{q \in \mathbb{Q} : q \ge 0,\ q^2 < 2\}$.

**Step 2.** $A$ is nonempty ($0 \in A$) and proper ($2 \notin A$), closed downward, and has no greatest element: for $q \ge 0$ in $A$, $q + \frac{2 - q^2}{2q + 3}$ is larger and still has square below $2$.

**Step 3.** Suppose $A = \{q : q < r\}$ for some rational $r$. Then $r^2 = 2$, impossible for a rational.

**Answer.** $A$ is a cut representing an irrational, and $A \cdot A = 2$.

**Check.** $1.4^2 = 1.96 < 2$ and $1.42^2 = 2.0164 > 2$, so $A$ separates the rationals at $\sqrt{2}$, as required.

### Counterexample

The rationals themselves show the construction is necessary: $S = \{q \in \mathbb{Q} : q^2 < 2\}$ is nonempty and bounded above in $\mathbb{Q}$ (by $2$, say) but has no least upper bound there. The cut version repairs this by adding the missing point as a set rather than as a number, which is exactly what order completeness asks for.
