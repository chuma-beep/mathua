# Open and Closed Sets

**Open and closed:** a set is open when every point has a ball around it inside the set, and closed when its complement is open; in a metric space arbitrary unions and finite intersections of open sets are open.

## Open sets

A subset of a metric space is open when every one of its points has an open ball, of some positive radius, contained entirely in the set. Open balls are themselves open, and the open sets are exactly the unions of balls. The empty set and the whole space are open, an arbitrary union of open sets is open, and a finite intersection of open sets is open, because the smallest of the finitely many radii can be chosen. An arbitrary intersection of open sets need not be open, as shrinking balls about a point show.

## Closed sets

A set is closed when its complement is open, which is equivalent to containing all of its limit points: a point is a limit point when every ball around it meets the set in some other point. Closed sets are closed under arbitrary intersections and finite unions, by the complementary laws from the open case. On the line the closed intervals are closed, and a set can be neither open nor closed, or both, since the empty set and the whole space are both.

## Relative and absolute

Openness depends on the ambient space. The interval from zero to one is open in itself but meets the whole line as a set that is not open there, and the same interval is closed as a subset of itself. To keep this straight, one speaks of relatively open sets, open in the subspace with the restricted metric. The subspace topology consists of exactly the intersections of the ambient open sets with the subspace, and every statement about open and closed sets is understood relatively when a subset is the whole world.

## Theorem (Open sets are closed under unions and finite intersections)

In a metric space, arbitrary unions of open sets are open and finite intersections of open sets are open. Complements interchange the two: a set is closed iff its complement is open.

## Proof

Let $U = \bigcup_i U_i$ with each $U_i$ open and take $x \in U$. Then $x \in U_j$ for some $j$, so some ball $B(x,r) \subseteq U_j \subseteq U$, and $U$ is open. For a finite intersection $V = U_1 \cap \cdots \cap U_n$ with $x \in V$, choose for each $i$ a radius $r_i$ with $B(x,r_i) \subseteq U_i$; then $r = \min_i r_i > 0$ because the family is finite, and $B(x,r) \subseteq V$. For the last claim, $x$ is a limit point of $A$ exactly when every ball about $x$ meets $A$, which is the negation of $x$ lying in an open ball inside $A^c$.

## Worked example

Show $\bigcap_{n=1}^{\infty}(-1/n, 1/n) = \{0\}$ and explain why the result is not open.

**Step 1.** $0$ lies in every interval, so it lies in the intersection.

**Step 2.** Any $x \ne 0$ has $|x| = \delta > 0$, and for $1/n < \delta$ we have $x \notin (-1/n, 1/n)$.

**Step 3.** The intersection is $\{0\}$, whose complement $\mathbb{R} \setminus \{0\}$ is open, so $\{0\}$ is closed, not open.

**Answer.** The infinite intersection of open sets need not be open.

**Check.** Every ball $(-\varepsilon, \varepsilon)$ about $0$ escapes $\{0\}$, so no ball lies inside the intersection, which is exactly the failure of openness.

### Counterexample

Finiteness in the intersection is essential, and the shrinking intervals show it. For each $n$ the interval $(-1/n, 1/n)$ is open, and their intersection is the single point $\{0\}$, which is not open in $\mathbb{R}$. Any proof that ignored the finiteness of the family would have to produce a positive $r \le 1/n$ for all $n$, which the Archimedean property forbids.
