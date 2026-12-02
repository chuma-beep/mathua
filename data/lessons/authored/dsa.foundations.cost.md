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

## Definition

A cost model assigns a cost to each primitive operation of an algorithm, and the running time \(T(n)\) is the total cost for an input of size \(n\). The asymptotic class of \(T\) is the set of functions that grow at the same rate: \(T(n) = \Theta(f(n))\) when constants \(c_1, c_2 > 0\) and a threshold \(n_0\) satisfy \(c_1 f(n) \le T(n) \le c_2 f(n)\) for all \(n \ge n_0\).

## Worked example

Take a triple loop that performs one comparison for each ordered pair of distinct indices and one addition for each index, giving \(T(n) = 3n^2 + 5n + 2\). To prove \(T(n) = \Theta(n^2)\), exhibit the constants. The lower bound is immediate: \(3n^2 \le T(n)\) for every \(n \ge 1\), so \(c_1 = 3\). For the upper bound, require \(3n^2 + 5n + 2 \le 4n^2\), which rearranges to \(5n + 2 \le n^2\). At \(n = 6\) the left side is 32 and the right side is 36, and the gap widens afterwards, so \(c_2 = 4\) works from \(n_0 = 6\). Hence \(3n^2 \le T(n) \le 4n^2\) for \(n \ge 6\).

## Derivation

The constants come from the ratio \(T(n)/n^2 = 3 + 5/n + 2/n^2\). As \(n\) grows, the last two terms shrink, so the ratio tends to 3 and is eventually trapped between 3 and 4. That is exactly the definition, and it also shows why the lower-order terms cannot change the class: they are bounded by a constant multiple of \(n\) and are absorbed once \(n\) exceeds the constants.

The same calculation justifies dropping the base of a logarithm only when it is a constant factor, since \(\log_b n = \log_2 n / \log_2 b\). It does not justify dropping the exponent of a polynomial, because \(n^2\) and \(n^3\) differ by a factor that grows without bound.

### Common mistake

Quoting the class without the model hides a real decision. A comparison sort and a radix sort are both "linear" under different cost models, one counting comparisons and the other counting digit passes, so a claim that one is faster must name the model that produced it.
