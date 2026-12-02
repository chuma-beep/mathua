# The Cantor Set

## Constructing the Cantor set

Begin with the closed interval from 0 to 1. Remove the open middle third, leaving two closed thirds. Remove the middle third of each remaining interval, and continue indefinitely. The Cantor set is the intersection of all the stages. It is closed because it is an intersection of closed sets, and it is bounded, hence compact.

At stage n there are 2 to the n closed intervals, each of length 3 to the minus n. The total length of the stage is therefore (2/3)^n, which tends to zero. The limiting set is not empty: endpoints of removed intervals survive, and many more points survive as well.

## What is removed

The complement is a countable union of open intervals, so its measure is the sum of the removed lengths. After n stages the removed total is 1 minus (2/3)^n, and in the limit the complement has measure 1. The Cantor set therefore has measure zero even though it is uncountable.

Membership can be described in base three. A point belongs to the Cantor set exactly when it has a ternary expansion using only the digits 0 and 2. This digit description makes the uncountability transparent: every binary sequence corresponds to a ternary sequence of 0s and 2s, and different sequences give different points.

## Properties of the remainder

The Cantor set is uncountable, has empty interior and has measure zero. It is a standard example showing that uncountable does not imply positive measure and that a set can be large in cardinality while small in length. It is also totally disconnected: between any two of its points there is a gap.

The set is self-similar, and its Hausdorff dimension is log 2 divided by log 3, a number between zero and one. That fractional dimension captures the way the set sits between a point and an interval. The Cantor set reappears in real analysis as a source of counterexamples and as a building block for singular functions.

## Theorem (Properties of the Cantor set)

Let $C$ be the set of $x \in [0,1]$ admitting a ternary expansion using only the digits $0$ and $2$. Then $C$ is closed, uncountable, has measure zero, is perfect, and is totally disconnected.

## Proof

$C$ is the complement of the open intervals removed in the construction, hence closed. The map from $\{0,2\}^{\mathbb{N}}$ to $C$ sending a digit sequence to its series is a bijection, so $C$ has cardinality continuum, hence is uncountable. At stage $n$ the remaining set has measure $(2/3)^n$, so $m(C) = \lim (2/3)^n = 0$. Every point of $C$ is a limit of other points, obtained by changing a far digit, so $C$ is perfect. If $C$ contained an interval, it would have positive measure, so it contains none, and between any two points there is a removed interval, making it totally disconnected.

## Worked example

Locate the point $0.1$ and verify it is not in $C$.

**Step 1.** Write $1/4$ in ternary: $1/4 = 0.020202\ldots_3$

**Step 2.** Every digit is $0$ or $2$, so $1/4 \in C$.

**Step 3.** By contrast $1/3 = 0.1_3 = 0.0222\ldots_3$ is an endpoint of a removed interval and lies in $C$, while $1/2 = 0.111\ldots_3$ uses the digit $1$ and is not in $C$.

**Answer.** $1/4$ and $1/3$ are in $C$, and $1/2$ is not.

**Check.** The midpoint of the removed middle third is $1/2$, which the construction removes at stage one, confirming the third claim.

### Counterexample

Measure zero does not force small cardinality, and the Cantor set is uncountable. Conversely a Cantor-like construction removing intervals of total length less than $1$ produces a fat Cantor set with positive measure yet the same topological structure, so the measure and the topology are independent. Neither property determines the other.
