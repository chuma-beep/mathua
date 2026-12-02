# Gini Impurity

**Gini impurity:** For a node with class probabilities $p_i$, the Gini impurity is $1 - \sum p_i^2$. It is the probability that two examples drawn at random from the node have different classes, so 0 means pure and larger values mean more mixed.

## Measuring how mixed a node is

For two classes with proportions $p$ and $1-p$, the impurity is $2p(1-p)$, which is largest at $p = 0.5$. A split is chosen to reduce the weighted impurity of the children, and the reduction is the information the split buys.

## Worked: Gini for 3 and 1

1. A node holds 3 examples of one class and 1 of another.
2. The proportions are $3/4$ and $1/4$.
3. The impurity is $1 - (9/16 + 1/16) = 6/16 = 0.375$.

A pure node of 4 examples of one class has impurity $1 - 1 = 0$, the best possible value.

## Choosing the split that lowers impurity

For each candidate split, compute the impurity of the left and right children, weight each by its share of the examples, and subtract from the parent's impurity. The split with the largest decrease wins. Gini and entropy usually choose similar splits; Gini avoids logarithms and is the default in many tree implementations.

## Theorem (Gini impurity measures the chance of a misclassification)

For a node with class proportions $p_k$, the Gini impurity is $1-\sum_kp_k^2$, equal to the probability that two independent draws from the node have different labels; a split is chosen to maximise the weighted impurity decrease.

## Proof

Drawing two labels independently, the probability they agree is $\sum_kp_k^2$, so the complement is the disagreement probability. The impurity is concave in $p$, zero at a pure node and maximal at the uniform distribution. The impurity decrease of a split is the parent impurity minus the weighted average of the children's, which is exactly the gain the greedy algorithm maximises.

## Worked example

**Step 1.** Parent with 50 positives and 50 negatives: $1-2(0.25)=0.5$.
**Step 2.** Split into two pure leaves: weighted impurity $0$.
**Step 3.** Split into $80/20$ and $20/80$: each child has $1-0.68=0.32$, weighted $0.32$.

**Answer.** impurity $0.5$ at the root, $0.32$ after the imperfect split, $0$ after the perfect one.

**Check.** The perfect split has zero impurity because each leaf is pure, which is the maximum possible gain of $0.5$.

### Common mistake

using Gini impurity and information gain interchangeably; they rank splits similarly but not identically, and the values are on different scales.
