# Bases and Subbases

**Basis:** A basis for a topology is a family of open sets such that every open set is a union of members of the family, and for any point in the intersection of two basis elements there is a basis element containing the point and staying inside the intersection.

## Generating a topology from smaller pieces

A basis is a set of building blocks: the topology is all unions of those blocks. The second condition makes intersections behave, which is what ensures the unions are closed under finite intersection. In a metric space the open balls form a basis, and the topology they generate is the metric topology.

## Worked: open intervals generate the line

1. Take the family of all open intervals $(a, b)$ in $\mathbb{R}$.
2. Any open set is a union of open intervals around its points, so it is a union of basis elements.
3. Given a point in $(a,b) \cap (c,d)$, the intersection is itself an open interval containing the point, so the basis condition holds.

A subbasis is weaker: it is any family whose finite intersections form a basis. The open rays $(-\infty, b)$ and $(a, \infty)$ form a subbasis for the usual topology on $\mathbb{R}$, because their intersections are the open intervals.

## Basis versus subbasis

A basis is closed under the operation of taking a smaller basis element inside an intersection; a subbasis need not be. Starting from a subbasis, take all finite intersections to get a basis, then all unions to get the topology. Starting from a basis, only the unions are needed.

## Theorem

**Theorem.** A metric space $(X,d)$ is separable if and only if it is second countable. In that case the family
$$ \mathcal{B} = \{ B(q, 1/n) : q \in D,\ n \in \mathbb{N} \} $$
is a countable basis, where $D$ is a countable dense subset.

## Proof

Suppose $D$ is countable and dense. The family $\mathcal{B}$ is countable as a product of two countable sets. Let $U$ be open and $x \in U$. Choose $r>0$ with $B(x,r)\subseteq U$ and then $n$ with $1/n < r/2$. Since $D$ is dense there is $q \in D$ with $d(x,q)<1/n$. For any $y \in B(q,1/n)$,
$$ d(x,y) \le d(x,q)+d(q,y) < 1/n + 1/n \le r, $$
so $x \in B(q,1/n) \subseteq U$. Hence every open set is a union of members of $\mathcal{B}$.

Conversely, if $\mathcal{B}$ is a countable basis, pick one point from each nonempty $B \in \mathcal{B}$; the resulting set is countable and meets every nonempty open set, hence is dense. $\square$

## Worked example

Show that $\mathbb{R}$ with the usual metric has a countable basis built from $\mathbb{Q}$.

**Step 1.** $\mathbb{Q}$ is countable and dense: between any two reals there is a rational.

**Step 2.** The family $B(q,1/n)$ with $q \in \mathbb{Q}$ and $n \ge 1$ is therefore countable.

**Step 3.** Test it on $(0.3,\,0.31)$. The point $0.305$ lies in it, so we need a basic ball inside the interval containing $0.305$. Take $n=1000$ and $q=0.305$: every point of $B(q,0.001)$ is within $0.001$ of $0.305$, hence inside $(0.3,0.31)$.

**Answer.** $\mathbb{Q}$ together with rational radii gives a countable basis for $\mathbb{R}$.

**Check.** The same construction works in $\mathbb{R}^n$ using $\mathbb{Q}^n$, which is why $\mathbb{R}^n$ is second countable.

### Counterexample

Let $X$ be an uncountable set with the discrete metric $d(x,y)=1$ for $x \ne y$. Every subset is open, so a basis must contain the singleton $\{x\}$ for every $x$, and no countable family can do that. The space has no countable basis even though every ball is as small as possible: separability, not local size, is what a countable basis needs.
