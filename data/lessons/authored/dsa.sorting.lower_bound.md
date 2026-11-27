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
