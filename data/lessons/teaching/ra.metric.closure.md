# Closure and Interior

**Closure and interior:** the closure adds every limit point, the interior removes every boundary point, and the boundary is what lies between them.

## The closure

The closure of a set is the set together with all of its limit points, and it is the smallest closed set containing the original. A point lies in the closure exactly when every ball around it meets the set, and equivalently when some sequence drawn from the set converges to it. The closure of an open interval adds its two endpoints, and the closure of the rationals is the whole line, which is the density of the rationals restated. The closure operation is idempotent, since closing a closed set adds nothing.

## The interior

The interior of a set is the largest open set contained in it, consisting of the points that have some ball entirely inside the set. It is the complement, taken in the closure, of the closure of the complement, so the interior and closure are dual operations. A point of a set is interior when every nearby point is still in the set, and the interior can be empty, as it is for the rationals, which contain no open interval at all. The set is open exactly when it equals its interior.

## The boundary

The boundary of a set is the set of points every ball around which meets both the set and its complement. It equals the closure minus the interior, and it is always a closed set. The boundary of an open interval is its two endpoints, the boundary of a disc is its circle, and the boundary of the rationals is the whole line. A set is both open and closed, such as the empty set, exactly when its boundary is empty, and a set is closed precisely when it contains its boundary.

## Theorem (The closure is the smallest closed superset)

For $A \subseteq X$ let $\overline{A}$ be the set of points whose every ball meets $A$. Then $\overline{A}$ is closed, contains $A$, and is contained in every closed set containing $A$.

## Proof

$A \subseteq \overline{A}$ because a point of $A$ has every ball containing it. To see $\overline{A}$ is closed, take $x \notin \overline{A}$; some ball $B(x,r)$ misses $A$. Every $y \in B(x,r)$ then has $B(y, r - d(x,y)) \subseteq B(x,r)$, so that ball misses $A$ too, and $y \notin \overline{A}$. Hence $B(x,r) \subseteq X \setminus \overline{A}$ and the complement is open. If $F$ is closed with $A \subseteq F$ and $x \notin F$, the open set $X \setminus F$ contains a ball about $x$ disjoint from $A$, so $x \notin \overline{A}$; hence $\overline{A} \subseteq F$.

## Worked example

Compute the closure of $A = \{1/n : n \ge 1\}$ in $\mathbb{R}$.

**Step 1.** Every $1/n$ lies in $A$, so it lies in the closure.

**Step 2.** For $x = 0$ and any $\varepsilon > 0$ some $1/n < \varepsilon$, so every ball about $0$ meets $A$.

**Step 3.** For $x \ne 0$ not of the form $1/n$, the distance to $A$ is positive, so some ball misses $A$.

**Answer.** $\overline{A} = A \cup \{0\}$.

**Check.** $A \cup \{0\}$ is closed: its complement is a union of open intervals, and $0$ is the only limit point not already in $A$.

### Counterexample

The closure can be much larger than the set, and density is the extreme case. $\overline{\mathbb{Q}} = \mathbb{R}$, because every interval contains a rational, so the closure of a countable set is uncountable. Anyone treating the closure as "the set plus finitely many points" is caught by this example.
