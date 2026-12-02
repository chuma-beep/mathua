# Backtracking

Backtracking explores a decision tree depth first and abandons a branch as soon as its partial assignment violates a constraint. It is exhaustive search with early pruning.

## The search tree

Each level fixes one decision. A node is a partial assignment, and a leaf is either a complete solution or a dead end.

## Pruning

A partial assignment that already violates a constraint cannot be completed, so the whole subtree is skipped. Good pruning decides whether backtracking is practical.

## N queens

Placing queens row by row, the constraints are column and both diagonals. A partial board with two queens attacking is pruned immediately.

To check your understanding, fix one decision per level, detect a violated constraint and place row by row.

Backtracking is complete because it explores every branch that survives pruning. Its cost is governed by how early the constraints fail.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (backtracking enumerates exactly the feasible solutions)

Consider a search over partial assignments where each node either extends a consistent partial assignment or is rejected because the partial assignment already violates a constraint. Then the leaves reached are exactly the feasible complete solutions, and no feasible solution is lost.

## Proof

The search tree contains every partial assignment that can still be extended to a complete assignment, because a node is pruned only when its partial assignment already violates a constraint. Any feasible complete solution has all of its prefixes consistent, since a violation in a prefix would persist in the full assignment, so its branch is never pruned and appears as a leaf. Conversely every leaf is a complete assignment whose prefixes never violated a constraint, so the full assignment is feasible. Induction on depth gives termination, because each level fixes one more variable from a finite domain.

## Worked example

Place four queens on a $4\times4$ board so that no two share a row, column or diagonal.

**Step 1.** Fix the column of each queen by its row, using a permutation. Put the first queen in column 1.

**Step 2.** The second queen cannot use column 1 or column 2 (diagonal), so try column 3.

**Step 3.** The third queen must avoid columns 1,3 and the diagonals from $(1,1)$ and $(2,3)$; columns 2 and 4 are both attacked, so backtrack.

**Step 4.** Try the second queen in column 4 instead. The third queen then takes column 2, and the fourth takes column 3? Check: $(1,1),(2,4),(3,2),(4,3)$ has differences $1-1=0$, $2-4=-2$, $3-2=1$, $4-3=1$; rows 3 and 4 both have difference 1, so they attack each other. Backtrack.

**Step 5.** Continuing the search leaves exactly the solutions $(2,4,1,3)$ and $(3,1,4,2)$.

**Answer.** There are two solutions for $n=4$, written as the column of the queen in each row.

**Check.** For $(2,4,1,3)$ the differences row minus column are $1-2=-1$, $2-4=-2$, $3-1=2$, $4-3=1$, all distinct, and the sums are $3,6,4,7$, all distinct, so no two queens share a diagonal.

### Common mistake

Undoing the state on the way out of a branch is part of backtracking: a solver that marks a column as used but never clears it will report too few solutions. Pruning a partial assignment that does not yet violate a constraint loses solutions, which is the opposite error.
