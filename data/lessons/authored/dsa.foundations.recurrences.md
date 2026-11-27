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
