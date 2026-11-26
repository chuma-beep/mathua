# Greedy algorithms and exchange arguments

A greedy algorithm builds a solution one decision at a time, always taking the choice that looks best at that moment and never reconsidering it. That is a claim about the future, not just the present: the locally best choice must be part of some globally optimal solution. When that claim is true, an exchange argument proves it. When it is false, a single counterexample shows it, and the example usually tells you what the greedy rule should have measured instead.

## The greedy choice

The running example is interval scheduling. The input is a finite set of intervals \([s_i, f_i)\) with \(s_i < f_i\), and a solution is a subset of pairwise disjoint intervals. The objective is to schedule as many intervals as possible.

The greedy rule is: sort the intervals by finishing time \(f_i\), then scan them in that order and take each interval whose start is at least the finish of the last interval taken. Call the result \(g_1, \dots, g_k\), in the order taken.

The rule is not the only candidate. Taking the earliest start first, or the shortest interval first, are also local rules, and both can be beaten; the next section proves that earliest finish cannot.

The greedy choice is the first step of the scan: among all intervals, take one with the smallest finishing time. Everything after it is the same problem on the intervals that start after \(f_{g_1}\), so the algorithm only has to be right about that first step.

## Exchange argument

**Theorem.** The earliest-finish greedy algorithm returns a maximum-size set of pairwise disjoint intervals.

*Proof.* Let \(g_1, \dots, g_k\) be the greedy schedule and let \(o_1, \dots, o_m\) be an optimal schedule, both listed in increasing order of finishing time. The claim is \(k = m\). It is enough to prove \(f_{g_i} \le f_{o_i}\) for every \(i \le \min(k,m)\), by induction on \(i\).

For \(i = 1\): \(g_1\) has the smallest finishing time of all intervals, so \(f_{g_1} \le f_{o_1}\).

For the step, assume \(f_{g_i} \le f_{o_i}\). The interval \(o_{i+1}\) starts at or after \(f_{o_i}\), hence at or after \(f_{g_i}\), so it is still available when the greedy scan reaches step \(i+1\). The greedy choice \(g_{i+1}\) is the available interval with the smallest finish, so \(f_{g_{i+1}} \le f_{o_{i+1}}\).

Now suppose \(k < m\). Then \(o_{k+1}\) is available after \(g_k\), because \(f_{g_k} \le f_{o_k}\) and \(o_{k+1}\) starts after \(f_{o_k}\). The greedy scan would have taken it, contradicting that the scan stopped at \(k\). Hence \(k \ge m\), and since \(m\) is optimal, \(k = m\). \(\square\)

The induction is the exchange: at each step the greedy interval can replace the optimal one without shortening the schedule, because it finishes no later and therefore leaves at least as much room. An exchange argument always has this shape, a feasible solution is transformed one decision at a time into the greedy one without losing value.

The proof uses two facts that a correct greedy proof must always supply: the greedy choice is feasible (it does not conflict with what was already taken), and it is safe (some optimal solution contains it). For interval scheduling, safety is exactly \(f_{g_1} \le f_{o_1}\).

## Counterexample

The same problem with a different local rule fails. Sort by start time and take every interval that does not overlap the last one taken. On the intervals

\[
[0,10), \quad [1,2), \quad [2,3), \quad [3,4),
\]

the earliest-start rule takes \([0,10)\) and then nothing, for one interval. The earliest-finish rule takes \([1,2), [2,3), [3,4)\), for three. So the earliest-start rule is not safe: its first choice cannot be exchanged into the optimal solution without losing two intervals.

**Example (greedy coin change fails).** Coin change shows the same failure in a different setting. With denominations \(1, 3, 4\) and target \(6\), the rule take the largest coin that fits gives \(4 + 1 + 1\), three coins, while \(3 + 3\) uses two. Here the local measure, the size of the coin, is not the right one; the greedy rule that does work measures the remaining problem, which is why the correct algorithm for general denominations is the dynamic program \(d(t) = 1 + \min_{c \le t} d(t-c)\) rather than a greedy scan.

A weighted version of interval scheduling fails for earliest finish as well. With weights, choosing the interval that finishes first can exclude a slightly later, much heavier interval, and no exchange repairs it; the correct method is again a dynamic program over the sorted endpoints. The counterexample is not a defect of one rule but evidence about what the rule has to measure.
