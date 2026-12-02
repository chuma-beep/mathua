# Locally Path-Connected Spaces

**Locally path-connected:** $X$ is locally path-connected if every point has a neighbourhood base of path-connected sets. Locally path-connected plus connected implies path-connected.

## Worked: Euclidean balls do the job

Check $\mathbb{R}^n$ at a point $x$:

1. Take any ball $B$ around $x$; balls form a neighbourhood base.
2. Any two points of $B$ join by the straight segment, which stays in $B$ by convexity.
3. Hence each basic neighbourhood is path-connected.

So manifolds are locally path-connected: they are locally Euclidean, hence locally ball-like.

## Worked: the bridge theorem

Prove connected plus locally path-connected gives path-connected:

1. Fix $x$; the set $U$ of points reachable from $x$ by paths is open, since path-connected neighbourhoods extend reachability.
2. The complement is likewise open: points outside $U$ have path-connected neighbourhoods missing $U$.
3. In a connected space one of the two opens is empty, so $U$ is everything.

So local path data assembles into global paths exactly when the space holds together.

## When local paths fail

Inspect the comb space at a baseline point:

1. Every neighbourhood of the baseline contains teeth segments plus gaps between teeth.
2. No such neighbourhood is path-connected: paths cannot cross the gaps near the baseline.
3. Yet the whole comb is path-connected via routes through the top handle.

So path-connected does not imply locally path-connected; the comb is the standard counterexample, and $\mathbb{Q}$ is neither.

## Theorem

**Theorem.** Let $X$ be locally path-connected. Then the path components of $X$ coincide with its components, and every component is open.

## Proof

Each path component $P$ is a union of path-connected sets containing a fixed point $x$, and a union of path-connected sets with a common point is path-connected, hence connected. So $P$ lies inside the component $C$ of $x$.

Conversely, fix $y \in C$. Because $X$ is locally path-connected, for each $z \in X$ there is a path-connected open neighbourhood $U_z$ of $z$. The sets $U_z \cap C$ are open in $C$ and cover $C$, and each is path-connected: two of its points are joined inside $U_z$, and that path lies in $C$ since $U_z \cap C$ is connected in $C$. Now $\{U_z \cap C\}$ is a cover of the connected set $C$ by pairwise intersecting path-connected open pieces, so $C$ is path-connected. Hence $C = P$. Openness follows because each path component is a union of the open sets $U_z$.

## Worked example

Let $X = \{(x,y) \in \mathbb{R}^2 : x \neq 0\}$, the plane with the $y$-axis removed.

**Step 1.** Each half-plane $H_+ = \{x > 0\}$ and $H_- = \{x < 0\}$ is convex, hence path-connected.

**Step 2.** Any two points of a half-plane are joined by the straight segment inside it, and that segment misses the removed axis.

**Step 3.** No path can cross from $x<0$ to $x>0$: the $x$-coordinate of a continuous path would have to take the value $0$, which is not in $X$.

**Answer.** The path components are $H_+$ and $H_-$, they equal the components, and each is open in $X$.

**Check.** $X$ is locally path-connected because it is open in $\mathbb{R}^2$, and open subsets of $\mathbb{R}^n$ have convex, hence path-connected, balls around each point.

### Counterexample

Local path-connectedness cannot be dropped. The topologist's sine curve

$$S = \{(x, \sin(1/x)) : 0 < x \le 1\} \cup (\{0\} \times [-1,1])$$

is connected but not path-connected: the curve part is a continuous image of $(0,1]$ but no path reaches the vertical segment. It also fails to be locally path-connected at points of $\{0\} \times [-1,1]$, which is exactly where the theorem's hypothesis breaks.
