# Connectedness

**Connected space:** A space $X$ is connected if it cannot be written as the disjoint union of two nonempty open sets. Equivalently, the only subsets that are both open and closed are the empty set and $X$ itself.

## Definition

Decide whether $(0, 1)$ union $(2, 3)$ is connected:

1. Take $U = (0, 1)$ and $V = (2, 3)$; both are open in the subspace.
2. They are disjoint, nonempty, and their union is the whole space.
3. So the space splits as two disjoint nonempty opens: it is disconnected.

So the definition is a splitting test: one successful split into disjoint nonempty opens proves disconnectedness.

## Examples and characterizations

Show the rationals $\mathbb{Q}$ are totally disconnected:

1. Pick rationals $p$ below $q$ and an irrational $r$ strictly between them.
2. Then $(-\infty, r)$ and $(r, \infty)$ are disjoint opens in $\mathbb{Q}$ separating $p$ from $q$.
3. Since every pair splits this way, no two rationals share a connected piece.

So intervals in $\mathbb{R}$ are connected, while $\mathbb{Q}$ shatters completely: irrationals cut between any two rationals.

## Separation by open sets

Prove [0, 1] is connected by contradiction:

1. Suppose disjoint nonempty opens $U, V$ in [0, 1] cover it, with 0 in $U$.
2. Let $s$ be the least point of $V$; then $s$ is a limit of points of $U$ below it.
3. Every neighbourhood of $s$ meets both $U$ and $V$, so $s$ lies in neither open set, contradicting the cover.

So closed intervals are connected: to disconnect a space you must exhibit the separating opens, and here none exist.

## Theorem

**Theorem.** Let $f : X \to Y$ be continuous and let $X$ be connected. Then $f(X)$ is connected.

## Proof

Suppose $f(X)$ were disconnected. Then there are open sets $U, V$ of the subspace $f(X)$ with $U \cap V = \varnothing$, $U \neq \varnothing$, $V \neq \varnothing$ and $U \cup V = f(X)$.

Because $f$ is continuous, $f^{-1}(U)$ and $f^{-1}(V)$ are open in $X$. They are disjoint, since a point of $X$ cannot map into both $U$ and $V$. Neither is empty, because $U$ and $V$ contain points of $f(X)$ and every such point is an image. Their union is $X$, because every $f(x)$ lies in $U \cup V$.

That is a separation of $X$, contradicting connectedness. Hence $f(X)$ is connected.

## Worked example

Take $f : [-1, 1] \to \mathbb{R}$, $f(x) = x^2$, and fix the subspace topology on the image.

**Step 1.** The interval $[-1,1]$ is connected: it is an interval of $\mathbb{R}$.

**Step 2.** $f$ is continuous, being a polynomial.

**Step 3.** The image is $f([-1,1]) = [0,1]$, since $x^2$ ranges over $[0,1]$ and every value is attained.

**Answer.** $[0,1]$ is connected, which agrees with the theorem because $[0,1]$ is an interval.

**Check.** A separation of $[0,1]$ would pull back along $f$ to a separation of $[-1,1]$: $f^{-1}([0,1/2)) = (-1/\sqrt{2}, 1/\sqrt{2})$ and $f^{-1}((1/2, 1]) = [-1,-1/\sqrt{2}) \cup (1/\sqrt{2}, 1]$, which are disjoint, open in $[-1,1]$ and cover it. That cannot happen, so the pull-back argument is consistent.

### Counterexample

Continuity is essential. Let $g : [0,1] \to \{0,1\}$ be

$$g(x) = \begin{cases} 0 & x < 1/2, \\ 1 & x \ge 1/2. \end{cases}$$

The domain $[0,1]$ is connected, but the image $\{0,1\}$ is not. Here $g^{-1}(\{0\}) = [0, 1/2)$ is not open in $[0,1]$, so $g$ is discontinuous at $1/2$ and the theorem does not apply.
