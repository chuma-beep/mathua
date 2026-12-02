# Supremum and Infimum

**Supremum:** the least upper bound of a set, the smallest number that no element of the set exceeds; the infimum is the greatest lower bound, defined by the matching dual condition.

## The least upper bound

An upper bound of a set is any number that every element of the set is at most. A set with an upper bound is bounded above, and among its upper bounds there may be a smallest one. That smallest upper bound is the supremum, also called the least upper bound. The infimum or greatest lower bound is the mirror image with the inequalities reversed. Neither need belong to the set, and this is exactly what separates them from the maximum and the minimum.

## Worked: a half-open interval

The half-open interval of all numbers x with nought less than x and x at most one is bounded above by one. No number smaller than one is an upper bound, because elements of the interval come arbitrarily close to one from below. So the supremum is one, and because one belongs to the interval it is also the maximum. The infimum is nought, but nought does not belong to the interval, so the set has no minimum. The supremum and the maximum differ precisely when the least upper bound is left out.

## Supremum versus maximum

A maximum is an element of the set that is at least every other element, so it must be in the set. The supremum may lie outside. For the open interval of numbers strictly between nought and one the supremum is still one, but the set has no maximum because one is excluded. A set can have a supremum and no maximum, but it can never have a maximum without the maximum being the supremum. When the set is unbounded above it has no real upper bound at all, which the extended line later absorbs with one symbol.

## Theorem (Epsilon characterisation of the supremum)

Let $S \subseteq \mathbb{R}$ be nonempty and bounded above. A real $s$ is $\sup S$ if and only if $s$ is an upper bound of $S$ and for every $\varepsilon > 0$ there is $x \in S$ with $x > s - \varepsilon$.

## Proof

Suppose $s = \sup S$. It is an upper bound by definition. If some $\varepsilon > 0$ had $x \le s - \varepsilon$ for all $x \in S$, then $s - \varepsilon$ would be a smaller upper bound, contradicting minimality. Conversely suppose $s$ is an upper bound with the $\varepsilon$ property and $u < s$ is an upper bound. Take $\varepsilon = s - u > 0$; some $x \in S$ exceeds $s - \varepsilon = u$, contradicting that $u$ bounds $S$. So no smaller upper bound exists and $s$ is the least.

## Worked example

Show $\sup\{1 - 1/n : n \ge 1\} = 1$.

**Step 1.** Every $1 - 1/n < 1$, so $1$ is an upper bound.

**Step 2.** Given $\varepsilon > 0$ choose $n > 1/\varepsilon$; then $1 - 1/n > 1 - \varepsilon$.

**Step 3.** The $\varepsilon$ condition holds, so the supremum is $1$.

**Answer.** $\sup S = 1$, and $1 \notin S$.

**Check.** The set is $\{0, 1/2, 2/3, 3/4, \ldots\}$, all strictly below $1$, and the gaps $1/n$ shrink without bound.

### Counterexample

A supremum need not be attained, so $\sup$ and $\max$ are different operations. For $S = (0,1)$ the supremum is $1$, but no element of $S$ equals $1$, so the maximum does not exist. Confusing the two produces the false claim that a bounded set always has a greatest element, which fails for every open interval.
