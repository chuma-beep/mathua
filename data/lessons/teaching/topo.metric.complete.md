# Completeness

**Complete space:** A metric space is complete when every Cauchy sequence converges to a point of the space. Cauchyness is about the terms getting close to each other; completeness is the promise that this is enough to guarantee a limit inside the space.

## Cauchy sequences do not name their limit

A Cauchy sequence satisfies the tolerance condition without reference to a target: for every $\varepsilon$ there is an $N$ beyond which any two terms are within $\varepsilon$. Every convergent sequence is Cauchy, but the converse can fail when the space has gaps.

## Worked: the rationals are not complete

1. Approximate $\sqrt{2}$ by rationals: 1, 1.4, 1.41, 1.414, and so on.
2. The terms get arbitrarily close to each other, so the sequence is Cauchy in $\mathbb{Q}$.
3. Its limit is $\sqrt{2}$, which is not rational, so the sequence has no limit in $\mathbb{Q}$.

The completion of $\mathbb{Q}$ fills exactly these gaps and produces $\mathbb{R}$.

## Compact implies complete

A Cauchy sequence in a compact metric space has a convergent subsequence, because every compact metric space is sequentially compact. The whole Cauchy sequence then converges to the same limit: once the tail is close to itself and one term is close to the limit, every later term is close to the limit. So compact spaces are complete, while complete spaces need not be compact.

## Theorem

**Theorem.** Let $(X,d)$ be complete and let $A \subseteq X$ carry the subspace metric. Then $A$ is complete if and only if $A$ is closed in $X$.

## Proof

Suppose $A$ is closed and $(a_n)$ is Cauchy in $A$. It is Cauchy in $X$, so it converges to some $x \in X$ by completeness of $X$. A convergent sequence's terms lie in $A$, so its limit lies in the closure of $A$; since $A$ is closed, $x \in A$ and the sequence converges in $A$.

Conversely suppose $A$ is complete and let $x \in \overline{A}$. For each $n$ choose $a_n \in A$ with $d(x,a_n)<1/n$. Then $d(a_n,a_m) < 1/n + 1/m$, so $(a_n)$ is Cauchy in $A$ and converges to some $a \in A$ by completeness. Limits are unique, so $x=a \in A$. Hence $\overline{A}=A$ and $A$ is closed. $\square$

## Worked example

Decide whether $(0,1]$ with the usual metric is complete.

**Step 1.** The sequence $a_n = 1/n$ lies in $(0,1]$ and is Cauchy.

**Step 2.** In $\mathbb{R}$ it converges to $0$.

**Step 3.** $0 \notin (0,1]$, so the sequence has no limit inside the space.

**Answer.** $(0,1]$ is not complete; its completion is $[0,1]$.

**Check.** $(0,1]$ is not closed in $\mathbb{R}$, so the theorem predicts incompleteness, and the explicit Cauchy sequence confirms it.

### Counterexample

$\mathbb{Q}$ with the usual metric is not complete, and the failure is not exotic. The decimal truncations $1,\,1.4,\,1.41,\,1.414,\dots$ are Cauchy and converge in $\mathbb{R}$ to $\sqrt{2}$, which is irrational. Completeness is a property of the space, not of the metric formula: the same distance function on a larger set can be complete.
