# Open and closed sets in the plane

A set is **open** when every point of it has a small disk around it that stays inside the set, and **closed** when its complement is open. The boundary is the set of points that every disk around them meets both inside and outside.

## Disks and interior points

The disk \(\{z : |z| < r\}\) is open: around any point of it there is room up to the boundary, so a smaller disk fits. The point on the boundary is not in the set, which is what makes the whole interior safe.

The set \(\{z : |z| \le r\}\) is not open, because a point with \(|z| = r\) has no disk that stays inside: every disk around it leaves through the circle.

## Boundaries and closure

The boundary of both sets is the circle \(|z| = r\). The closure of the open disk is the closed disk, and the interior of the closed disk is the open one, so the boundary is exactly the difference.

A half-plane such as \(\{z : \operatorname{Re} z > 0\}\) is open, and its boundary is the imaginary axis. Included (closed) and excluded (open) boundaries are the whole distinction.

## Classifying a set

Ask two questions: does the set contain its boundary, and does its complement? A set that contains no boundary point is open, one that contains all of them is closed, and one that contains some is neither.

"Both open and closed" is possible, but only for the empty set and the whole plane in this setting, not for a disk or a half-plane, which is why the option is a distractor rather than a classification.

## Theorem (open sets in metric spaces)

Let $X$ be a metric space. A subset $U \subseteq X$ is open iff for every $x \in U$ there is $r>0$ with $B(x,r) \subseteq U$. Arbitrary unions of open sets are open, and finite intersections of open sets are open.

## Proof

Suppose the ball condition holds and let $x \in U$ with witness $r$. Every $y \in B(x,r)$ gets the ball $B(y, r - d(x,y))$, which is contained in $B(x,r) \subseteq U$ by the triangle inequality, so $B(x,r) \subseteq U$ and $U$ is a neighbourhood of each of its points. Conversely, an open $U$ that is a neighbourhood of each point trivially satisfies the condition with $r$ from the definition.

For unions: if $x \in \bigcup_i U_i$ then $x \in U_j$ for some $j$, giving a ball inside $U_j \subseteq \bigcup_i U_i$. For finite intersections: take the minimum of the finitely many radii; the minimum of finitely many positive numbers is positive, which is exactly why the statement fails for infinite intersections.

## Worked example

Show that $(0,1)$ is open in $\mathbb{R}$ and that $[0,1]$ is not, and verify the intersection failure.

**Step 1.** For $x \in (0,1)$ take $r = \min(x, 1-x) > 0$. Then $B(x,r) = (x-r, x+r) \subseteq (0,1)$.

**Step 2.** At $0 \in [0,1]$ every ball $(-r,r)$ contains negative numbers, so no ball lies inside $[0,1]$.

**Step 3.** For the infinite intersection, $\bigcap_{n\ge1}(-1/n, 1/n) = \{0\}$, which is not open.

**Answer.** $(0,1)$ is open, $[0,1]$ is not, and the intersection of the shrinking intervals is not open.

**Check.** Complement duality: $[0,1]$ is closed because its complement $(-\infty,0)\cup(1,\infty)$ is a union of open intervals, hence open.

### Common mistake

Believing an infinite intersection of open sets is open. Each $(-1/n, 1/n)$ is open but the intersection is a single point; only finitely many radii can be minimised.
