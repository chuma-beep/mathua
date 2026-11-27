# Cost models and asymptotic notation

Objective: measure the work an algorithm performs as a function of input size, then compare functions by growth rather than by one machine's timings. The concept comes first because every later claim about sorting, searching or graph traversal is a claim about this function.

A cost model fixes what counts as one step. Counting comparisons is the usual choice for sorting and searching, counting edge examinations for graph algorithms and counting array writes for in-place methods. The model is a decision: a comparison of two large integers may cost more than a comparison of two bits, and a model that hides that difference is still useful when the inputs grow.

## Counting operations

For a loop that runs once for every pair \(1 \le i < j \le n\), the number of iterations is \(n(n-1)/2\). A single loop over \(n\) items performs \(n\) iterations. A loop whose counter doubles starts at 1 and stops after \(\lfloor \log_2 n \rfloor + 1\) iterations. These counts are exact for the stated model, so they can be checked against a trace before any asymptotic notation is used.

## Asymptotic classes

Write \(T(n) = \Theta(f(n))\) when positive constants \(c_1, c_2\) and a threshold \(n_0\) satisfy \(c_1 f(n) \le T(n) \le c_2 f(n)\) for every \(n \ge n_0\). Big-O gives only the upper bound, big-Omega only the lower bound and Theta gives both. In a sum of terms the fastest-growing term decides the class, because lower-order terms are absorbed by the constants once \(n\) is large. A polynomial \(3n^3 + 7n^2 + 2n\) is \(\Theta(n^3)\), not \(\Theta(n^3 + n^2)\).

## Worst, average and amortized

Worst-case time bounds every input of size \(n\). Average-case time needs a distribution over inputs and is a statement about that distribution, not about a typical run on one machine. Amortized time averages the cost of a sequence of operations without assuming a distribution: a dynamic array that doubles its capacity copies \(n-1\) elements over \(n\) insertions, so the amortized cost per insertion is constant even though one insertion costs linear time. The three claims answer different questions and must not be substituted for one another.

A learner should be able to count a loop exactly, name the dominant term and say which of the three claims a stated bound makes.
