# Domains in the complex plane

A **domain** is a set that is both open and connected. The two requirements are independent, and a set that fails either one is not a domain, however natural it looks.

## Openness

Openness says the set has no boundary points of its own: every point is surrounded by a small disk that stays inside. The open unit disk is open; the closed disk is not, and the real axis is not open in the complex plane, because a point on the line has no disk that stays on it.

Openness is about the interior, not about shape, so a set with a hole can still be open as long as the hole's boundary is excluded.

## Connectedness

Connectedness says the set cannot be split into two disjoint, non-empty open pieces. Two disjoint open disks are open but not connected, so they are not a domain even though each piece is.

The punctured plane \(\mathbb{C} \setminus \{0\}\) is connected despite the missing point: two points can be joined by a path that goes around the origin. Connectedness is about whether paths can travel inside the set, not about whether the set has holes.

## Both at once

A domain needs the two properties together: an open set in which any two points can be joined by a path that stays inside. The punctured plane, an open disk, the upper half-plane and an annulus \(\{z : 1 < |z| < 2\}\) all qualify.

The closed disk fails openness, and the union of two disjoint open disks fails connectedness, the two failure modes are different, and an explanation that separates them is the one that teaches the definition.

## Worked example

Decide whether $D_1 = \{z : |z| < 1\}$ and $D_2 = \{z : |z| > 1\}$ are domains, and whether $D_3 = \mathbb{C} \setminus \{0\}$ is one.

**Step 1.** $D_1$ is open (every point has a ball inside) and path connected, so it is a domain.

**Step 2.** $D_2$ is open and path connected as well: any two points outside the unit disc join by an arc outside it.

**Step 3.** $D_3$ is open and path connected but not simply connected, and it is still a domain: simple connectivity is not part of the definition.

**Answer.** All three are domains; $D_3$ is a domain that is not simply connected.

**Check.** The function $1/z$ is holomorphic on $D_3$, which is the standard reason the punctured plane is the first interesting non-simply-connected domain.

## Theorem (A domain is open and connected)

A domain in $\mathbb{C}$ is a nonempty open connected subset of $\mathbb{C}$. Equivalently, it is a nonempty open set in which any two points are joined by a polygonal path inside the set, and on a domain a locally constant function is constant.

## Derivation

Openness is required so that differentiability, a limit over a neighbourhood, makes sense at every point. Connectedness is required so that the identity theorem has something to act on: if $f$ is holomorphic on a domain and vanishes on a set with an accumulation point, then $f$ vanishes identically, and the proof propagates vanishing along paths, which needs path connectedness inside the domain. For open subsets of $\mathbb{C}$, connectedness and path connectedness coincide, because open connected subsets of a locally path-connected space are path connected; the plane is locally path connected, so the two notions agree.
