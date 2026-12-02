# Hyperbolic groups

A hyperbolic group has a Cayley graph in which every geodesic triangle is thin. Trees are the extreme case, with thinness constant zero.

## Trees

Every geodesic triangle in a tree is a tripod. Each side lies in the union of the other two, so the thinness constant \(\delta\) is zero.

## Hyperbolic space

Real hyperbolic \(n\)-space has boundary a sphere of dimension \(n - 1\). The visual boundary is one dimension lower than the space.

## Growth

Non-elementary hyperbolic groups have exponential growth. The growth rate is a quasi-isometry invariant of the group.

To check your understanding, read the thinness constant, subtract one from the dimension and recognise exponential growth.

Thin triangles are the negative-curvature condition for groups.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (free groups are hyperbolic, and hyperbolicity is a quasi-isometry invariant).** A geodesic metric space $X$ is $\delta$-hyperbolic if every geodesic triangle is $\delta$-thin: each side lies in the $\delta$-neighbourhood of the other two. Every tree is $0$-hyperbolic, hence every free group is hyperbolic. If $X$ and $Y$ are quasi-isometric geodesic spaces and $X$ is hyperbolic, then $Y$ is hyperbolic for some (possibly larger) constant.

## Proof

Trees: let $T$ be a tree and $[x,y], [y,z], [z,x]$ the unique geodesics forming a triangle. Their union is a subtree, and for any point $p$ on $[x,y]$ the complement $T \setminus \{p\}$ has components; the paths from $p$ to $z$ must leave through one of them, and the first point where the path meets $[y,z] \cup [z,x]$ lies on $[x,z]$ or $[y,z]$ at distance at most the distance from $p$ to $z$ that stays inside $[x,y]$. A cleaner formulation: three points in a tree have a unique median $m$ lying on all three geodesics, so every point of $[x,y]$ is within $\max(d(p,m))$ of $m$, and hence on the union of the other two sides when $p = m$; in fact $[x,y] \subseteq [x,m] \cup [m,y] \subseteq [x,z] \cup [z,y]$, so the triangle is $0$-thin.

Invariance: suppose $f : X \to Y$ is a quasi-isometry with constants $A, B, C$ and $X$ is $\delta$-hyperbolic. Take a geodesic triangle in $Y$ with vertices $y_1,y_2,y_3$. Choose $x_i$ with $d(y_i, f x_i) \le C$, and a geodesic triangle in $X$ on $x_1,x_2,x_3$, which is $\delta$-thin. A point $q$ on $[y_1,y_2]$ lies within $C + A\delta' + B$ of some point of $[y_1,y_3] \cup [y_3,y_2]$, where $\delta'$ accounts for the distortion of the images of the $X$-geodesics, which are quasi-geodesics in $Y$; the Morse lemma says a quasi-geodesic in a hyperbolic space stays within a bounded distance of the geodesic with the same endpoints, and that bound depends only on $A, B, \delta$. Combining the two constants gives a $\delta_Y$ independent of the triangle.

## Worked example

Show that $\mathbb{Z}$ is hyperbolic and compute the thinness of a triangle in its Cayley graph.

**Step 1.** The Cayley graph of $\mathbb{Z}$ with generator $1$ is the bi-infinite path, a tree.

**Step 2.** Take the triangle with vertices $0, 3, -2$. The geodesics are $[0,3] = \{0,1,2,3\}$, $[3,-2] = \{-2,\dots,3\}$ and $[-2,0] = \{-2,-1,0\}$.

**Step 3.** The side $[3,-2]$ already contains both other sides, so every point of every side lies on another side.

**Step 4.** Therefore the triangle is $0$-thin and $\mathbb{Z}$ is $0$-hyperbolic.

**Answer.** $\mathbb{Z}$ is a tree, hence $0$-hyperbolic; $\delta = 0$ suffices.

**Check.** The general bound: a group is hyperbolic if its Cayley graph is hyperbolic for one generating set, and $\mathbb{Z}$ with any finite generating set is quasi-isometric to the path, so the invariance theorem gives the same conclusion.

### Counterexample

$\mathbb{Z}^2$ is not hyperbolic. In the grid, take the triangle with vertices $(0,0)$, $(n,0)$ and $(0,n)$, and the geodesic from $(n,0)$ to $(0,n)$ that goes $(n,0) \to (n,1) \to \dots \to (n,n) \to (n-1,n) \to \dots \to (0,n)$, the "far corner" path. The point $(n,n)$ lies on that geodesic and has distance $n$ from both axes. Every geodesic from $(n,0)$ to $(0,n)$ stays at distance at least $n/2$ from the point $(0,0)$, and the two axis sides are the sets $\{(k,0)\}$ and $\{(0,k)\}$, whose closest points to $(n,n)$ are at distance $n$. So no constant $\delta$ bounds the thinness of these triangles as $n$ grows, and $\mathbb{Z}^2$ is not hyperbolic for any $\delta$. This matches the classification: a finitely generated group is hyperbolic exactly when it has linear Dehn function, and $\mathbb{Z}^2$ has a quadratic one.
