# Nested Intervals

**Nested interval property:** a decreasing sequence of nonempty closed bounded intervals has a nonempty intersection, and when their lengths tend to zero the intersection is a single point.

## The property

Take intervals that shrink inside one another: each is contained in the previous, all are closed and bounded, and none is empty. Their intersection is not empty. The proof looks at the left endpoints, which increase, and the right endpoints, which decrease. The increasing left endpoints are bounded above by every right endpoint, so by completeness they have a supremum, and that supremum lies in every interval. When the lengths tend to zero the supremum is forced to be the only common point.

## Why closedness matters

The word closed in the statement is doing real work. The open intervals from nought to one over n are nested, nonempty, bounded and shrinking, yet their intersection is empty, because no positive number is below every one over n. Closedness keeps the limiting point inside each interval; dropping it lets the common point escape. Boundedness is doing work too: nested rays such as the intervals from n to infinity have empty intersection.

## The bisection method

Nested intervals are the machine behind several existence theorems. To locate a point with a desired property, halve the current interval and keep the half that still has the property; the halves form a nested sequence whose unique common point is the answer. This is how the intermediate value theorem finds a root and how the Bolzano-Weierstrass theorem extracts a convergent subsequence. The method is also practical: it bounds the position of the answer to within the current length.

## Theorem (Nested interval property)

Let $[a_n, b_n]$ be closed bounded intervals with $[a_{n+1}, b_{n+1}] \subseteq [a_n, b_n]$ for all $n$. Then $\bigcap_n [a_n, b_n] \neq \emptyset$. If in addition $b_n - a_n \to 0$, the intersection is a single point.

## Proof

The sequence $(a_n)$ is nondecreasing and bounded above by $b_1$, so $a = \sup_n a_n$ exists by order completeness. For each $n$, $a_n \le a$ and $a \le b_n$, since every $b_n$ is an upper bound of $\{a_k\}$: for $k \le n$, $a_k \le a_n \le b_n$, and for $k > n$, $a_k \le b_k \le b_n$. Hence $a \in [a_n, b_n]$ for every $n$. If $a < a'$ both lay in the intersection then $b_n - a_n \ge a' - a > 0$ for all $n$, contradicting convergence of the lengths to $0$.

## Worked example

Take $a_n = 1 - 1/n$ and $b_n = 1 + 1/n$.

**Step 1.** $[a_{n+1}, b_{n+1}] \subseteq [a_n, b_n]$ because $1 - 1/(n+1) > 1 - 1/n$ and $1 + 1/(n+1) < 1 + 1/n$.

**Step 2.** $b_n - a_n = 2/n \to 0$.

**Step 3.** The supremal left endpoint is $\sup (1 - 1/n) = 1$.

**Answer.** $\bigcap_n [1 - 1/n, 1 + 1/n] = \{1\}$.

**Check.** $1$ lies in every interval, and any $x \ne 1$ has $|x - 1| = \delta > 0$, so for $2/n < \delta$ it lies outside.

### Counterexample

Closedness is essential. The nested open intervals $(0, 1/n)$ have empty intersection: for any $x > 0$ choose $n > 1/x$ and $x \notin (0, 1/n)$. Boundedness is essential too: the nested closed sets $[n, \infty)$ have empty intersection, since no real exceeds every natural number.
