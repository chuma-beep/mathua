# Path-Connected Spaces

**Path-connected:** $X$ is path-connected if any two points $x,y$ join by a continuous path $p:[0, 1]\to X$ with $p(0)=x$ and $p(1)=y$. Every path-connected space is connected; the converse fails.

## Worked: intervals are path-connected

Join $x$ and $y$ in $(0, 1)$:

1. Set $p(t)=(1-t)x+ty$, the straight-line segment between them.
2. Each $p(t)$ stays strictly between $x$ and $y$, hence inside $(0, 1)$.
3. $p$ is continuous with $p(0)=x$ and $p(1)=y$.

So intervals are path-connected via linear paths, and the same formula works in $\mathbb{R}^n$.

## Worked: the punctured plane stays path-connected

Join two points in $\mathbb{R}^2$ minus the origin:

1. If the straight segment misses the origin, take it.
2. Otherwise detour: travel from $x$ outward to a circle clearing the origin, arc around, then head into $y$.
3. The detour is a concatenation of continuous paths, hence a path in the punctured plane.

So deleting one point does not disconnect by paths: go around the hole.

## When connected does not imply path-connected

Inspect the topologist's sine curve $S=\{(x,\sin(1/x)):x>0\}$ plus its limit segment $L=\{0\}\times[-1, 1]$:

1. $S$ union $L$ is connected: $L$ consists of limit points of $S$.
2. Any path from $S$ to $L$ would have to oscillate infinitely fast approaching $L$, breaking continuity at the endpoint.
3. Hence no path joins the curve to the segment, though no open split separates them.

So path-connected is strictly stronger: this space is connected but not path-connected, and $\mathbb{Q}$ is neither.

## Theorem

**Theorem.** Every path-connected space is connected.

## Proof

Let $X$ be path-connected and suppose $X = U \cup V$ with $U, V$ disjoint, non-empty and open in $X$. Pick $u \in U$ and $v \in V$. By path-connectedness there is a continuous $\gamma : [0,1] \to X$ with $\gamma(0) = u$ and $\gamma(1) = v$.

Then $\gamma^{-1}(U)$ and $\gamma^{-1}(V)$ are open in $[0,1]$, disjoint, cover $[0,1]$, and are non-empty because they contain $0$ and $1$ respectively. That is a separation of the connected interval $[0,1]$, which is impossible. Hence no such $U, V$ exist and $X$ is connected.

## Worked example

Let $X = \mathbb{R}^2 \setminus \{(0,0)\}$.

**Step 1.** Take two points $p, q \in X$.

**Step 2.** If the segment $[p,q]$ misses the origin, join them by that segment.

**Step 3.** Otherwise $p$ and $q$ lie on opposite rays through the origin; pick a third point $r$ with $r \neq 0$ and $r$ not on the line through $p$ and $q$, for instance a point with a component off that line.

**Step 4.** The segments $[p,r]$ and $[r,q]$ each miss the origin, because a segment through the origin would force $r$ onto the line $pq$.

**Answer.** $X$ is path-connected, therefore connected. With $p = (1,0)$, $q = (-1,0)$, $r = (0,1)$, the broken path $p \to r \to q$ lies in $X$.

**Check.** The map $t \mapsto (1-t)p + tr$ is continuous and never zero for $t \in [0,1]$: its only zero would be at $t$ with $(1-t)p = -tr$, which needs $r$ parallel to $p$.

### Counterexample

The converse fails. The topologist's sine curve $S$ is connected, as the closure of a connected set, but it is not path-connected: a path starting in the curve part has a first point of accumulation on the segment $\{0\} \times [-1,1]$, and continuity forces the whole segment to be reached, after which the path cannot leave it without leaving $S$. So connectedness does not imply path-connectedness.
