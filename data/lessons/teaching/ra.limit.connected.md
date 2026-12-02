# Connected Sets

**Connected:** a set that cannot be written as the union of two nonempty pieces separated from each other; on the real line the connected sets are exactly the intervals.

## Separation and connectedness

A set is disconnected when it can be split into two nonempty pieces, each disjoint from the other and neither meeting the other's limit points. Connectedness is the denial of that: no such split exists. On the real line the connected sets are exactly the intervals, whether bounded or not and whether open, closed or half-open. The definition is topological rather than metric, so it survives the passage to general spaces, where connectedness is again the absence of a separation.

## Why intervals are connected

Suppose an interval were split into two separated nonempty pieces and let one point come from each. The segment between them lies inside the interval, because an interval contains everything between any two of its points. Moving along that segment from one chosen point to the other, the membership would have to change, and the point where it changes could be assigned to neither piece without contradicting the separation. This is the intermediate value idea in topological dress, and it is why the connected subsets of the line are the intervals.

## Continuity preserves connectedness

A continuous function carries a connected set to a connected set, because a separation of the image would pull back, through continuity, to a separation of the domain. This gives a clean proof of the intermediate value theorem: the interval is connected, its image under a continuous function is connected, hence an interval, so every value between the endpoint values is attained. The same argument shows that a continuous real function on a connected set has a connected image, which is exactly what the theorem asserts.

## Theorem (Continuous images of connected sets are connected)

If $X$ is connected and $f : X \to Y$ is continuous, then $f(X)$ is connected.

## Proof

Suppose $f(X) = A \cup B$ with $A$, $B$ nonempty, disjoint and open in the subspace topology. Then $f^{-1}(A)$ and $f^{-1}(B)$ are nonempty, disjoint, and open in $X$ by continuity, and their union is $X$, contradicting connectedness.

## Worked example

Show the image of $[0,1]$ under $f(x) = x^2$ is an interval.

**Step 1.** $[0,1]$ is connected, being an interval.

**Step 2.** $x^2$ is continuous.

**Step 3.** So $f([0,1])$ is connected, and a connected subset of $\mathbb{R}$ is an interval.

**Answer.** The image is $[0,1]$, an interval, consistent with the theorem.

**Check.** The image contains $f(0) = 0$ and $f(1) = 1$ and every value between, since $x \mapsto x^2$ is increasing and continuous.

### Counterexample

Connectedness can be lost when the map is not continuous. Let $f : [0,1] \to \mathbb{R}$ be $0$ on $[0, 1/2)$ and $1$ on $[1/2, 1]$. The domain is connected but the image is $\{0,1\}$, which is disconnected. Continuity is what forbids the jump, and removing it produces exactly this split.
