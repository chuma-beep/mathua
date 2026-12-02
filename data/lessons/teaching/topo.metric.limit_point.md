# Limit Points

**Limit point:** A point $x$ is a limit point of a set $A$ when every neighbourhood of $x$ contains a point of $A$ other than $x$. The point $x$ itself need not belong to $A$, which is why limits can sit outside the set.

## Every neighbourhood meets the set again

The definition is local and repeatable: no matter how small the ball around $x$, it still catches some point of $A$. In a metric space this is the same as saying some sequence of points of $A$, all different from $x$, converges to $x$. A point of $A$ that is not a limit point is isolated.

## Worked: the limit point of 1/n

1. Take $A = \{1/n : n \ge 1\}$.
2. Every ball around 0 has radius $r > 0$ and contains some $1/n$ once $n$ is large enough.
3. No $1/n$ is a limit point: a ball of radius smaller than the gap to its neighbours contains no other point of $A$.

So the only limit point is 0, and 0 is not in $A$.

## Closed sets contain their limit points

A set is closed exactly when it contains all its limit points. The interval $[0,1]$ is closed because the only limits of sequences inside it are points of $[0,1]$; the interval $(0,1]$ is not closed because 0 is a limit point it omits. This is why closedness can be checked with sequences in a metric space.

## Theorem

**Theorem.** For $A \subseteq X$ in a metric space, $x$ is a limit point of $A$ if and only if every ball $B(x,r)$ meets $A\setminus\{x\}$. Equivalently, there is a sequence of distinct points of $A$ converging to $x$.

## Proof

The first equivalence is the definition of limit point rewritten with a neighbourhood base of balls.

For the sequential form, suppose every ball meets $A\setminus\{x\}$. Choose $a_n \in A\setminus\{x\}$ with $d(x,a_n)<1/n$; then $a_n \to x$. The points may repeat, but only finitely often for each value, so passing to a subsequence if necessary makes them distinct (or simply note $d(x,a_n)\to 0$ forces infinitely many distinct values when $x$ is a limit point). Conversely if distinct $a_n \to x$, every ball contains some $a_n \ne x$. $\square$

## Worked example

Find the limit points of $A=\{1/n : n \ge 1\}\cup\{0\}$ in $\mathbb{R}$.

**Step 1.** For $x \ne 0$ and $x \notin A$: since $1/n \to 0$, the set $A$ is bounded away from $x$ once $n$ is large, so some ball around $x$ misses $A$.

**Step 2.** For $x=1/k$: a ball of radius smaller than the distance to the nearest other point of $A$ meets $A$ only in $1/k$ itself, so $1/k$ is not a limit point.

**Step 3.** Near $0$: every $(-\varepsilon,\varepsilon)$ contains some $1/n$, so $0$ is a limit point.

**Answer.** The only limit point is $0$, so $\overline{A}=A$ and $A$ is closed.

**Check.** $A$ is compact as a closed bounded subset of $\mathbb{R}$, consistent with it having exactly one accumulation point.

### Counterexample

In a discrete metric space no set has a limit point, because $B(x,1/2)=\{x\}$ already meets $A$ only in $x$. Consequently "closed" and "contains all its limit points" are equivalent only because the latter is stated with respect to the topology: in a discrete space every set is closed and none has limit points, which is consistent, but any intuition that limit points are plentiful fails.
