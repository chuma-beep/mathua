# Dynamic programming

Dynamic programming replaces a search over exponentially many candidates with a table over a small set of states. It is correct only when the problem has optimal substructure and the subproblems overlap and can be ordered so that every dependency is already computed. Both conditions are checked here on one problem, coin change, from the recurrence through the filled table to the reconstructed solution.

## Optimal substructure and overlapping subproblems

A problem has optimal substructure when an optimal solution to a whole instance contains optimal solutions to its subinstances. Optimal substructure alone is not enough: a divide-and-conquer recursion also has it, and is efficient because its subproblems are disjoint. Dynamic programming needs the subproblems to overlap, so that the same subproblem is reached by many routes and can be solved once and reused.

The third requirement is an order. The state graph must be acyclic, or at least the dependencies must admit a well-founded order, so that filling the table in that order never reads an entry that is still unknown. For coin change the ordering is by amount, because every transition lowers the amount.

**Why the recurrence is valid (cut argument).** Let \(d(t)\) be the fewest coins that make amount \(t\) from denominations \(c_1,\dots,c_k\). Suppose an optimal solution for \(t\) uses coin \(c\) first. The remaining coins make \(t-c\). If some other solution made \(t-c\) with fewer coins, replacing that part would give a smaller solution for \(t\), contradicting optimality. Hence the remainder is solved optimally, which is exactly what the recurrence assumes.

**Example (greedy fails).** Greedy choice, always taking the largest coin that fits, fails. With denominations \(\{1,3,4\}\) and target \(6\), greedy takes \(4\), then \(1\), then \(1\), using three coins, while \(3+3\) uses two. The greedy choice is locally largest and globally wrong, so the recurrence must compare alternatives rather than commit to one.

## The coin-change recurrence

For denominations \(c_1,\dots,c_k\) and amount \(t\), set \(d(0)=0\) and

\[
d(t) = 1 + \min_{\,c_i \le t\,} d(t-c_i), \qquad d(t) = \infty \text{ if no } c_i \le t .
\]

The base case is the empty sum. Each candidate charges one coin and asks for the best way to make the remainder, which is the cut argument in formula form.

**Worked table** for \(\{1,3,4\}\) up to \(6\):

| \(t\) | 0 | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|---|
| \(d(t)\) | 0 | 1 | 2 | 1 | 1 | 2 | 2 |

The entries follow left to right: \(d(4)=1+\min(d(3),d(1),d(0))=1\), and \(d(6)=1+\min(d(5),d(3),d(2))=1+1=2\), achieved by \(3+3\). The greedy answer of three coins is visible as a value the table improves on.

The state is only the amount, so the table has one row. A problem whose state must also record which items were used, or a position in a sequence, has a table indexed by both, and the same argument applies to each additional coordinate.

## Reconstruction and counting

Filling the value table answers "how many" or "how much", not "which". To reconstruct one optimal solution, store in a second table which coin achieved the minimum at each amount, then walk backwards from the target. At amount \(6\) the recorded coin can be \(3\), giving \(6 \to 3 \to 0\) and the solution \(3+3\).

Ties are the subtle case. Suppose two coins both achieve the minimum at some amount; then several optimal solutions exist. A single recorded choice still reconstructs one of them, and the reconstructed solution is optimal because it follows transitions that achieved the recorded values. What a single choice column cannot do is enumerate all optima, and a reconstruction routine that reads it as unique is wrong about the solution set even when it is right about the value.

Counting is a different recurrence and must not reuse the minimisation table. To count unordered ways to make \(t\), let \(w(t)\) be the number of multisets of coins summing to \(t\). Processing one denomination at a time gives

\[
w(t) \mathrel{+}= w(t-c)
\]

for each coin \(c\), with \(w(0)=1\) and the coin loop outside the amount loop. For \(\{1,3,4\}\) and \(t=6\) this yields \(w=(1,1,1,2,3,3,4)\), so there are four ways: \(4+1+1\), \(3+3\), \(3+1+1+1\) and \(1+1+1+1+1+1\).

The order of the loops carries the meaning. With the amount outside and the coins inside, the same multiset is counted once per ordering, so the result counts sequences of coins instead of ways. That is a legitimate count for a different question, and using it for "ways" silently multiplies the answer by the number of orderings.

A last check on any dynamic program: the answer must be read from the entry that corresponds to the original instance, the transitions must stay inside the table, and every state must be reachable in the chosen order. A table that is filled in the wrong order can still produce plausible numbers, which is why the dependency order is part of the correctness argument rather than an implementation detail.

## Theorem (dynamic programming is correct when subproblems nest)

If a problem's optimal value satisfies a Bellman equation $V(s)=\min_{a}\{c(s,a)+V(s')\}$ over smaller states $s'$, and the table is filled in an order where every $s'$ is computed before $s$, then the computed table equals the true optimal value at every state.

## Proof

Induct on the size of the state. For the smallest states the recurrence has no successors and the base value is the answer. For a general state $s$, every $s'$ in the recurrence is strictly smaller, so by hypothesis the table already holds $V(s')$. Minimising $c(s,a)+V(s')$ over the legal actions therefore reproduces the true minimum, because the optimal completion of any first action is itself optimal for the successor state: if a cheaper completion existed for $s'$, replacing the tail would improve the solution through $s$, contradicting optimality. This is the principle of optimal substructure.

## Worked example

Edit distance from "kitten" to "sitting" with unit costs for insert, delete and substitute.

**Step 1.** Base row $d(0,j)=j$ and base column $d(i,0)=i$.

**Step 2.** Compare "k" with "s": $d(1,1)=1$ (substitute), and the rest of the first row of the table follows from $d(i,j)=\min\{d(i-1,j)+1,\ d(i,j-1)+1,\ d(i-1,j-1)+[a_i\ne b_j]\}$.

**Step 3.** Filling the table row by row gives $d(6,7)$, with the diagonal matches "i","t","t" contributing no cost at positions 2, 4 and 5.

**Answer.** The distance is $3$: substitute "k"$\to$"s", substitute "e"$\to$"i", insert "g".

**Check.** Three operations are needed because a lower bound is available: "kitten" and "sitting" differ in length by one (so at least one insertion) and share only three positions in place, so at least two substitutions are required, giving $1+2=3$.

### Common mistake

Recursion without memoisation recomputes the same states exponentially often; the table is what turns an exponential search into a polynomial one. Filling the table in an order that reads a state before it is computed (for instance reading the current row while writing it) silently produces wrong answers.
