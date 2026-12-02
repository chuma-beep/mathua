# Recurrences and divide-and-conquer analysis

Objective: turn a recursive algorithm into a recurrence, solve the recurrence and read the solution as a complexity claim. This concept follows the cost model because a recurrence is only meaningful once the cost of one subproblem and one combine step is fixed.

A divide-and-conquer algorithm splits a problem of size \(n\) into \(a\) subproblems of size \(n/b\), solves them recursively and spends \(f(n)\) work combining the results. The recurrence is \(T(n) = aT(n/b) + f(n)\) with a declared base case.

## Unrolling a recurrence

For \(T(n) = T(n-1) + d\) with \(T(1) = c\), substitution gives \(T(n) = c + d(n-1)\), which is \(\Theta(n)\). For \(T(n) = T(n-1) + n\) with \(T(1) = 1\), the sum is \(1 + 2 + \cdots + n = n(n+1)/2\), which is \(\Theta(n^2)\). Unrolling is the right first method when the subproblem size shrinks by a constant, because the number of levels is then linear.

## The master theorem

When \(f(n) = \Theta(n^d)\), compare \(d\) with \(\log_b a\). If \(\log_b a < d\) the combine step dominates and \(T(n) = \Theta(n^d)\). If the two are equal the work is spread evenly across levels and \(T(n) = \Theta(n^d \log n)\). If \(\log_b a > d\) the leaves dominate and \(T(n) = \Theta(n^{\log_b a})\). The theorem is a shortcut for a recursion tree, not a replacement for the base case: the base case fixes the constant that the asymptotic class hides.

## Recursion trees and leaf counts

Draw one node per subproblem and write its combine cost beside it. The total work is the sum over levels. For \(T(n) = 2T(n/2) + n\) with \(n = 2^k\), every level costs \(n\) and there are \(k+1\) levels including the leaves, so \(T(n) = n(k+1) = \Theta(n \log n)\). The number of leaves is \(a^k\), which is why the leaf term decides the class when \(a\) is large. A recurrence whose recursive calls have unequal sizes needs a different argument, such as the substitution method or a careful tree bound.

The learner should be able to write the recurrence from the algorithm, solve it by one of the three methods and state whether the bound is worst-case or expected.

## Definition

A divide-and-conquer recurrence expresses the cost on \(n\) items through the cost on smaller inputs, for example \(T(n) = aT(n/b) + f(n)\) with \(T(1) = 1\). The master theorem compares \(f(n)\) with \(n^{\log_b a}\): if \(f\) grows more slowly the leaves dominate, if the two match every level contributes equally and if \(f\) grows faster the root dominates, subject to a regularity condition in the third case.

## Worked example

Solve \(T(n) = 4T(n/2) + n\) with \(T(1) = 1\) for \(n = 2^k\). Unrolling gives level 0 cost \(n\), level 1 cost \(4(n/2) = 2n\), level 2 cost \(16(n/4) = 4n\), and in general level \(j\) costs \(2^j n\). There are \(k = \log_2 n\) levels above the leaves, and the leaves number \(4^k = n^2\) at cost 1 each. The total is

\[
T(n) = n(1 + 2 + 4 + \cdots + 2^{k-1}) + n^2 = n(2^k - 1) + n^2 = 2n^2 - n.
\]

So \(T(n) = \Theta(n^2)\). Checking with \(n = 4\): the formula gives 28, and the recurrence gives \(4T(2) + 4 = 4 \cdot 6 + 4 = 28\).

## Derivation

The unrolling is a geometric series, and its ratio decides the answer. Here the ratio is 2, so the bottom level is the largest and the total is dominated by the \(n^2\) leaves. In \(T(n) = 2T(n/2) + n\) the ratio is 1, every level costs \(n\), and the total is \(n\log_2 n + n\). In \(T(n) = T(n/2) + n\) the ratio is \(1/2\), the top level costs \(n\) and the sum is bounded by \(2n\).

The master theorem is a shortcut for exactly this comparison. The critical exponent is \(\log_b a\): here \(\log_2 4 = 2\), \(f(n) = n\) grows more slowly than \(n^2\), so the leaves dominate and the class is \(\Theta(n^2)\). When the recurrence is not of the required form, for example when the subproblems have unequal sizes, unrolling or a recursion tree is still valid and the theorem is not.

### Common mistake

Adding the level costs and forgetting the leaves gives \(n(2^k - 1)\), which is \(\Theta(n^2)\) here but \(\Theta(n)\) when the leaf term is smaller. The leaves are not a rounding error; in the leaf-dominated case they are the answer.
