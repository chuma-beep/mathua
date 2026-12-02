# Probability tree diagrams

A probability tree draws the stages of a random process as branches, with each branch labelled by the conditional probability of that stage given the path so far.

## Branches and paths

The first split covers the outcomes of the first stage. Each later split covers a stage conditional on the branch it grows from. Two draws without replacement from a bag of 5 red and 3 blue counters give first branches \(5/8\) and \(3/8\). After a red counter is gone the next red has probability \(4/7\), while after blue it is \(5/7\).

## Multiplying along a path

The probability of a complete path is the product of its branch probabilities. The path red then red has probability \((5/8)(4/7) = 20/56 = 5/14\). The path red then blue has \((5/8)(3/7) = 15/56\). Blue then red gives the same value, because both orderings select the same pair of counters.

## Complementary paths

The leaf probabilities sum to 1, which is a check and also a shortcut. The probability of at least one red in two draws is \(1 - (3/8)(2/7) = 1 - 6/56 = 50/56\). The complement path, blue then blue, is cheaper than the three paths it replaces.

A tree is worth drawing whenever a process has two or three stages, because the picture keeps each condition visible.

## Worked example

A bag holds $5$ red and $3$ blue counters. Two are drawn without replacement. What is the probability of one red and one blue, in either order?

The path red then blue has probability

$$\frac{5}{8}\cdot\frac{3}{7} = \frac{15}{56},$$

and the path blue then red has

$$\frac{3}{8}\cdot\frac{5}{7} = \frac{15}{56}.$$

The two paths are disjoint, so the probability is $30/56 = 15/28 \approx 0.536$.

The complement check is quick: red then red is $(5/8)(4/7) = 20/56$, blue then blue is $(3/8)(2/7) = 6/56$, and $30/56 + 20/56 + 6/56 = 1$.

## Derivation

A tree is the chain rule drawn out. For a path $s_1, s_2, \dots, s_k$, the multiplication rule applied repeatedly gives

$$P(s_1, \dots, s_k) = P(s_1)P(s_2 \mid s_1)\cdots P(s_k \mid s_1, \dots, s_{k-1}).$$

Each branch probability is conditional on the path from the root, which is why the second draw in the example uses a denominator of $7$ rather than $8$.

The leaves of a complete tree form a partition of the sample space. Their probabilities therefore sum to one, and the probability of any event is the sum of the leaf probabilities inside it. That is the law of total probability with the partition supplied by the tree. At every node, the branch probabilities out of that node sum to one, which gives a second check at each stage rather than only at the leaves.
