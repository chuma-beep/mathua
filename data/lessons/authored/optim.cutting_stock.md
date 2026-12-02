# The cutting stock problem

The cutting stock problem cuts rolls of fixed length into ordered pieces while using as few rolls as possible. Each cutting pattern is a column, and the pattern set is far too large to list.

## The pattern model

A variable counts how many rolls are cut with a given pattern. The demand constraints require enough pieces of each length, and the objective counts rolls.

## Column generation

The linear relaxation is solved over a small subset of patterns. The reduced cost of a missing pattern is a knapsack problem, and a negative reduced cost means the pattern should be added.

## The integer step

The linear solution is usually fractional, and a branch-and-price step restores integrality. Rounding the pattern counts first is a fast heuristic, but it can miss the optimum by a wide margin.

To check your understanding, count rolls per pattern, solve a restricted master and notice fractional counts.

Cutting stock is the textbook column generation problem: the master is easy, the pricing problem is a knapsack, and integrality is the remaining work.

## Worked example

Stock length \(10\), item A of width \(3\) with demand \(6\), item B of width \(4\) with demand \(4\). Patterns satisfying \(3a + 4b \le 10\) include \((3,0)\), \((2,1)\), \((1,1)\), \((0,2)\) and \((0,1)\).

**Step 1.** The LP over all patterns is \(\min \sum_p x_p\) subject to \(\sum_p a_p x_p \ge 6\) and \(\sum_p b_p x_p \ge 4\).

**Step 2.** Its optimum is \(3.5\), from \(x_{(2,1)} = 3\) and \(x_{(0,2)} = 0.5\), as computed in the column-generation lesson.

**Step 3.** Rounding up gives \(4\) rolls, for example \(3\) of pattern \((2,1)\) and \(1\) of pattern \((0,2)\).

**Step 4.** That integer plan supplies A: \(6\) and B: \(3 + 2 = 5\), meeting both demands with \(4\) rolls.

**Answer.** The integer optimum is \(4\), against an LP bound of \(3.5\): an integrality gap of \(0.5\).

**Check.** Three rolls cannot work, because \(3\) of pattern \((2,1)\) give only \(3\) B's and any other mix of three patterns meets at most one demand; so \(4\) is optimal.

## Derivation

The cutting stock problem is a set covering integer program with one variable per feasible cutting pattern and one constraint per item. Its LP relaxation is solved by column generation because the pattern set is exponentially large, and the pricing problem is a knapsack. The integrality gap can be large in general, but the LP bound is usually tight, and rounding heuristics with a residual problem close the gap in practice. Because patterns are indivisible, the problem is genuinely harder than the LP: the fractional solution splits a pattern across rolls, which no physical cutting can do.

### Common mistake

Rounding each fractional pattern variable up independently and adding the results. That overcounts rolls; the residual demand must be recomputed after rounding, because the rounded patterns already cover part of it.
