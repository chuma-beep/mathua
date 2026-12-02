# Paracompact spaces

Paracompact spaces studies paracompactness supplies locally finite refinements of open covers. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Refinements

Refinements starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Local finiteness

Local finiteness carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Partitions of unity

Partitions of unity interprets the result and checks it against the definition. Compare with a second example and state what the answer means in paracompact spaces.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem (Stone).** Every metric space is paracompact: every open cover admits a locally finite open refinement.

## Proof

Let $\{U_i\}$ be an open cover of a metric space $(X,d)$. Well-order the cover and define, for $n \ge 1$ and each $i$, the set $V_{i,n}$ of points $x$ with $d(x, X \setminus U_i) \ge 1/n$ and $d(x, X \setminus U_j) < 1/(n+1)$ for all $j < i$. Each $V_{i,n}$ sits inside $U_i$, and every point lies in some $V_{i,n}$ because the first cover element containing it has positive distance from the complement. Thicken each $V_{i,n}$ to the open ball of radius $1/(4n)$ about it. A ball of radius $1/(4n)$ meets only the finitely many sets $V_{j,m}$ with $m \le 4n$ and $j$ preceding the largest index appearing there, so the thickened family is locally finite and refines the cover after discarding empty members.

## Worked example

Cover $\mathbb{R}$ by $U_n = (n-1, n+1)$ for $n \in \mathbb{Z}$.

**Step 1.** The family $W_n = (n - 1/2, n + 1/2)$ satisfies $W_n \subset U_n$.

**Step 2.** A point $x$ lies in $W_n$ only for the two integers nearest $x$, so the family is locally finite.

**Answer.** $\{W_n\}$ is a locally finite open refinement, as the theorem promises.

**Check.** $\bigcup_n W_n = \mathbb{R}$, since every $x$ lies within $1/2$ of an integer.

### Counterexample

The first uncountable ordinal space $[0, \omega_1)$ is countably compact, so every locally finite family of nonempty open sets is finite. The cover by initial segments $[0, \alpha)$ for $\alpha < \omega_1$ therefore has no locally finite open refinement: any refinement would be finite, and a finite union of bounded initial segments is bounded. Paracompactness is not implied by collectionwise normality alone.
