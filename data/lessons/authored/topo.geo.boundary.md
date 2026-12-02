# Group boundaries

The boundary of a hyperbolic group is the set of directions at infinity. A line has two boundary points, a lattice in \(n\) dimensions has a sphere, and a free group has a Cantor set.

## The line

The boundary of \(\mathbb{Z}\) consists of two points, one at each end. It is the zero-dimensional sphere \(S^0\).

## Lattices

The boundary of \(\mathbb{Z}^n\) for \(n \ge 2\) is a sphere of dimension \(n - 1\). The plane gives a circle, and three-space gives a two-sphere.

## Free groups

The boundary of a free group of rank at least two is a Cantor set. It has topological dimension zero, unlike the spherical boundaries of lattices.

To check your understanding, count the boundary points, subtract one from the dimension and recognise the Cantor set.

The boundary records the directions in which a group can escape.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (a quasi-isometry of hyperbolic spaces induces a homeomorphism of boundaries).** Let $X$ and $Y$ be proper geodesic hyperbolic spaces and $f : X \to Y$ a quasi-isometry. Then $f$ extends to a homeomorphism $\partial f : \partial X \to \partial Y$ between the visual boundaries, where $\partial X$ is the set of equivalence classes of geodesic rays under bounded distance.

## Proof

A geodesic ray is a map $\gamma : [0,\infty) \to X$ with $d(\gamma(s), \gamma(t)) = |s-t|$. Two rays are equivalent when their Hausdorff distance is finite; in a proper hyperbolic space every pair of equivalent rays stays within $2\delta$ of each other by the Morse lemma applied to the quasi-geodesic formed by one ray and the reverse of the other.

Define $\partial f$ on the class of a ray $\gamma$ as follows. The image $f \circ \gamma$ is a quasi-geodesic ray, because $f$ distorts distances by at most $A$ and $B$. By the Morse lemma in the hyperbolic space $Y$, it lies within a constant $R(A,B,\delta_Y)$ of a geodesic ray $\eta$, and $\eta$ is unique up to bounded distance. Set $\partial f([\gamma]) = [\eta]$.

Well defined: if $\gamma'$ is within $r$ of $\gamma$, then $f\gamma'$ is within $Ar + B$ of $f\gamma$, and Morse gives the same $\eta$. Injectivity and surjectivity: a quasi-inverse $g$ of $f$, which exists by the symmetry part of the quasi-isometry theorem, defines $\partial g$, and $\partial g \circ \partial f$ fixes each class because $g f \gamma$ is within bounded distance of $\gamma$; hence $\partial f$ is a bijection with inverse $\partial g$. Continuity: convergence of rays to a boundary point is equivalent to the rays staying close on longer and longer initial segments, and a quasi-isometry preserves that relation, so preimages of open sets are open.

## Worked example

Compute the boundaries of two hyperbolic groups.

**Step 1.** For $X = \mathbb{R}$ the geodesic rays from $0$ are $t \mapsto t$ and $t \mapsto -t$, and every other ray is within bounded distance of one of them (a ray must eventually go monotonically to $+\infty$ or $-\infty$ at unit speed).

**Step 2.** Hence $\partial \mathbb{R}$ has two points, and with the topology of convergence on compact sets it is the two-point compactification.

**Step 3.** For $X$ the $4$-regular tree, a ray is an infinite reduced path from the root. Two rays are equivalent exactly when they agree from some point on, so a boundary point is an infinite reduced word.

**Step 4.** With the topology in which two rays are close when they agree on a long initial segment, the boundary is homeomorphic to the Cantor set: it is compact, perfect, and totally disconnected.

**Answer.** $\partial \mathbb{Z}$ is two points and $\partial F_2$ is a Cantor set.

**Check.** Both are compact and metrizable, as the boundary of a proper hyperbolic space always is; the two-point space is not perfect while the Cantor set is, so the boundaries distinguish the groups, as they must, since $\mathbb{Z}$ and $F_2$ are not quasi-isometric.

### Counterexample

The construction needs hyperbolicity. In $X = \mathbb{R}^2$, geodesic rays from the origin are the straight half-lines, and two rays are at bounded distance only if they are the same ray, so the boundary as defined above is the whole circle of directions. Now perturb the metric by a quasi-isometry that stretches the plane unevenly, for instance $f(x,y) = (x, y + \sin x)$ with derivative bounded between $0$ and $2$: it is a quasi-isometry, but the images of the coordinate rays are not within bounded distance of straight rays, and the induced map on directions is not well defined as a map of ray classes, because two rays that coincide asymptotically in the plane can be sent to curves that diverge. The invariance theorem recovers exactly what hyperbolicity supplied: a unique geodesic representative within bounded distance of every quasi-geodesic, which $\mathbb{R}^2$ does not have.
