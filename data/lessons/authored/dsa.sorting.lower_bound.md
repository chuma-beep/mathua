# The comparison-sorting lower bound

Objective: prove that any comparison sort needs \(\Omega(n \log n)\) comparisons in the worst case, and identify the assumptions that make the proof valid. This concept follows recurrence analysis because it explains why the \(n \log n\) algorithms that come next cannot be improved within the comparison model.

A comparison sort learns about the input only by asking questions of the form "is key \(x\) less than key \(y\)?" Each answer has two outcomes, so a sequence of comparisons is a binary decision tree.

## Decision trees and leaves

Every input permutation must end at a distinct leaf, because two different permutations that reach the same leaf would receive the same output and one of them would be sorted incorrectly. There are \(n!\) input permutations of \(n\) distinct keys, so the decision tree has at least \(n!\) leaves. A binary tree of height \(h\) has at most \(2^h\) leaves, so \(2^h \ge n!\) and \(h \ge \lceil \log_2(n!) \rceil\). Stirling's formula gives \(\log_2(n!) = \Theta(n \log n)\).

## The height bound

For \(n=4\), \(n! = 24\) and \(2^4 = 16 < 24 \le 32 = 2^5\), so at least five comparisons are needed in the worst case even though some inputs finish in four. The bound is a worst-case statement: an algorithm may sort a particular input with fewer comparisons, and an average-case claim needs a distribution over inputs.

## What the lower bound assumes

The argument assumes that the only access to the keys is pairwise comparison and that the \(n\) keys are distinct. If keys are small integers, a counting sort can beat the bound by using the values as array indices. If many keys are equal, the number of distinct permutations falls and so does the number of leaves. The model matters: the lower bound is a theorem about comparison sorts, not about all possible algorithms.

A structured assumption item asks the learner to separate the hypotheses the bound needs from assumptions that are stronger than necessary or irrelevant, such as stability or an in-place requirement. Those properties are useful, but neither is used in the decision-tree argument.

The learner should be able to count leaves, derive the height bound and say precisely which assumptions the theorem requires.

## Definition

In the comparison model an algorithm may inspect keys only by comparing two of them and may branch on the result. A lower bound is a statement that every algorithm in the model needs at least a stated number of comparisons on some input of size \(n\).

## Worked example

Sort three distinct keys \(a, b, c\). There are \(3! = 6\) possible orders. A decision tree that sorts them needs at least \(\lceil \log_2 6 \rceil = 3\) comparisons, because a tree of height 2 has at most 4 leaves and cannot distinguish 6 outcomes. One tree of height 3 exists: compare \(a\) with \(b\), then place \(c\) by comparing it with the larger and, if needed, with the smaller. So the worst case is exactly 3 comparisons. Two of the six orders finish in two comparisons and the other four need three, so the average is \(8/3\).

## Derivation

Every comparison has two outcomes, so a decision tree of height \(h\) has at most \(2^h\) leaves. A correct sorting algorithm must reach a distinct leaf for each of the \(n!\) input orders, so \(2^h \ge n!\), which gives \(h \ge \log_2(n!)\).

Stirling's approximation turns this into a familiar form. Since \(\log_2(n!) = \sum_{k=1}^{n} \log_2 k\) and the sum is at least the integral of \(\log_2 x\) from 1 to \(n\),

\[
\log_2(n!) \ge n \log_2 n - \frac{n}{\ln 2} + O(\log n).
\]

The leading term is \(n \log_2 n\), so no comparison sort can beat \(\Theta(n \log n)\) in the worst case. Merge sort attains the bound up to a constant, which is why the two results are usually quoted together.

The model matters. Counting sort and radix sort run in linear time because they inspect key values rather than only comparing them, so the lower bound does not apply to them.

### Common mistake

The bound is on comparisons, not on running time in every model. A radix sort that runs in \(O(n)\) under a digit model does not contradict the theorem, and the theorem does not say that sorting is impossible in linear time.
