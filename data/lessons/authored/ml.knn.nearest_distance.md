# Nearest-neighbour distance

## Measuring to the neighbours

A nearest-neighbour classifier stores the training points and, for a new query, finds the ones closest to it. The label is then decided by those neighbours, so the distance computation is the whole of the method.

The distance is the ordinary Euclidean one, and comparing squared distances is enough because squaring does not change which is smallest.

## Squared distances

Squared distance keeps the arithmetic in whole numbers and avoids a square root per point, which matters when there are many points to compare. The nearest point is the same either way, so the square root is a cost with nothing to buy.

For the point \((1, 2)\), the squared distance is 5, and a training point at \((4, 6)\) is at squared distance 25, so the first is nearer.

## Choosing k

Using one neighbour makes the decision depend on a single training point, which is noisy. Using several and taking a vote is smoother, and the number to use is a parameter chosen by validation rather than by a formula.

The method needs no training at all, which is its virtue and its cost: the work moves entirely to prediction time, and every query is compared with every stored point.

## Theorem (nearest-neighbour classification is a local average)

The $k$-nearest-neighbour rule predicts the majority label among the $k$ closest training points; as $n\to\infty$ with $k/n\to0$ and $k\to\infty$ it converges to the Bayes error, and with $k=1$ its error is at most twice the Bayes error.

## Proof

The first statement is the standard consistency theorem: the $k$ nearest neighbours concentrate near the query point, so their labels estimate the conditional probability there, and the majority vote converges to the Bayes decision. The factor-two bound for $k=1$ follows by comparing the error at a query point with the average error over a small ball around it, since the nearest neighbour is inside that ball with high probability.

## Worked example

**Step 1.** Training points on a line: $(0,A),(1,A),(2,B),(3,B)$, query at $2.4$ with $k=3$.
**Step 2.** Distances $0.4,1.4,0.6$ to points $2,1,3$, so the three nearest are labels $B,A,B$.
**Step 3.** Majority is $B$.

**Answer.** prediction $B$ with $k=3$.

**Check.** With $k=1$ the answer is also $B$, but a single noisy point at distance $0.4$ could have flipped it, which is why $k>1$ is used.

### Common mistake

using $k$ even for a two-class problem; ties then need a rule and the vote is unstable.
