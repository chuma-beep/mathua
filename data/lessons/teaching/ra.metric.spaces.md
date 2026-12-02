# Metric Spaces

**Metric space:** a set with a distance function that is nonnegative, symmetric, vanishes exactly on equal points and obeys the triangle inequality.

## The axioms

A metric on a set is a function that assigns to each ordered pair of points a nonnegative number, called their distance, subject to four conditions: the distance is zero exactly when the points are equal, it is symmetric, and it satisfies the triangle inequality that the distance from one point to a third never exceeds the sum of the distances through any intermediate point. The triangle inequality is the one that does the work, because it controls how errors accumulate. Every argument on the line that used the absolute value generalises once these four properties are assumed.

## The examples

The real line with the absolute value, the plane with the usual straight-line distance, and any set with the discrete metric that assigns one to distinct points and zero to equal ones are all metric spaces. So are spaces of functions, where the distance between two functions is the supremum of their difference, provided the supremum is finite. The same abstract language describes all of them, so a theorem proved from the axioms holds for every example at once, which is the economy a metric space buys.

## Balls and the topology

The open ball of radius r around a point is the set of points whose distance from it is strictly less than r. Balls are the metric reading of open intervals, and they generate the open sets: a set is open when every point of it has a ball contained in the set. Two metrics on the same set are equivalent when they generate the same open sets, which is also the same notion of convergence. The whole topological vocabulary of neighbourhood, interior, closure and compactness is rebuilt from balls.

## Theorem (The discrete metric)

On any set $X$ the function $d(x,y) = 0$ when $x = y$ and $d(x,y) = 1$ otherwise is a metric, and every subset of $X$ is both open and closed.

## Proof

Positivity and symmetry are immediate. For the triangle inequality, if $x = z$ then $d(x,z) = 0 \le d(x,y) + d(y,z)$. Otherwise $d(x,z) = 1$, and at least one of $d(x,y)$, $d(y,z)$ equals $1$, since $y$ cannot equal both $x$ and $z$ when they differ. So the inequality holds. For openness, the ball of radius $1/2$ about $x$ is $\{x\}$, so every singleton is open; arbitrary unions give every subset.

## Worked example

Describe convergence in the discrete metric on $\mathbb{R}$.

**Step 1.** A sequence converges to $L$ when for every $\varepsilon > 0$ eventually $d(x_n, L) < \varepsilon$.

**Step 2.** Taking $\varepsilon = 1/2$ forces $d(x_n, L) < 1/2$, which by definition means $x_n = L$.

**Step 3.** So the sequence must be eventually constant.

**Answer.** $x_n \to L$ in the discrete metric exactly when $x_n = L$ for all large $n$.

**Check.** The sequence $1, 1/2, 1/3, \ldots$ converges in the usual metric but has $d(x_n, 0) = 1$ for every $n$, so it does not converge in the discrete one.

### Counterexample

Not every symmetric positive function is a metric. On $\mathbb{R}$ take $d(x,y) = (x-y)^2$. Then $d(0,2) = 4$ while $d(0,1) + d(1,2) = 1 + 1 = 2$, so the triangle inequality fails, and it fails because squaring exaggerates large distances relative to the sum of small ones.
