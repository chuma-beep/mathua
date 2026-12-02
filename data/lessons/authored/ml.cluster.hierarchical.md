# Hierarchical clustering

Hierarchical clustering studies hierarchical clustering builds a nested sequence of merges. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Merge distances

Merge distances starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Dendrogram height

Dendrogram height carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Cutting the tree

Cutting the tree interprets the result and checks it against the definition. Compare with a second example and state what the answer means in hierarchical clustering.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (agglomerative clustering merges by linkage)

Starting from singletons, agglomerative clustering repeatedly merges the closest pair according to a linkage rule: single (minimum distance), complete (maximum), average, or Ward (increase in within-cluster variance); the result is a dendrogram cut at a chosen height.

## Proof

Each linkage defines a dissimilarity between clusters that is monotone under merging for single, complete and average linkage, so the dendrogram heights are nondecreasing and a cut gives a valid partition. Ward's criterion is the increase in the total within-cluster sum of squares, which makes it equivalent to a least-squares merge; the naive algorithm costs $O(n^3)$ and can be reduced with priority queues.

## Worked example

**Step 1.** Points $0,1,4,5$ on a line, single linkage.
**Step 2.** Merge $0$ and $1$ at height 1, and $4$ and $5$ at height 1.
**Step 3.** Merge the two pairs at height 3, giving clusters $\{0,1\}$ and $\{4,5\}$.

**Answer.** two clusters at cut height 2, one cluster above 3.

**Check.** Single linkage merges at the minimum inter-cluster distance, which is $4-1=3$ here, matching the height.

### Common mistake

cutting the dendrogram at a height chosen after seeing the labels; the cut is a modelling decision and must be validated.
