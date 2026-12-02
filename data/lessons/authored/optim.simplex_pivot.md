# The simplex pivot

The simplex method moves from one basic feasible solution to an adjacent one by exchanging a basic variable for a non-basic variable. The exchange is a pivot, and the rules for choosing the entering and leaving variable guarantee that the objective does not increase. Repeating until no improving exchange exists gives an optimal vertex.

## Choosing an entering variable

In the objective row, a negative reduced cost for a non-basic variable means increasing that variable lowers the objective. Any such column can enter, and the most negative is a common choice. If every reduced cost is non-negative, the current basis is optimal and the method stops.

## Performing a pivot

Divide the pivot row by the pivot entry to make it one, then eliminate the entering column from every other row, including the objective row. The result is a new tableau with a new basis. The right-hand side stays non-negative if the leaving row was chosen by the minimum ratio test.

## Testing optimality

Optimality is the absence of an improving entering column. In the tableau this means every entry of the objective row is at least zero for a minimization problem. The test is local to the tableau, yet it certifies global optimality because of linear programming duality.

The pivot is the elementary step of the simplex method. One pivot, one ratio test and one optimality check are enough to follow any small instance by hand.

## Worked example

Run one pivot on max \(3x+2y\) subject to \(x+y+s_1=4\), \(x+s_2=3\).

**Step 1. Choose the entering variable.** The reduced cost of \(x\) is \(3\), the largest, so \(x\) enters.

**Step 2. Ratio test.** \(4/1=4\) and \(3/1=3\), so \(s_2\) leaves at ratio \(3\).

**Step 3. Pivot.** The row \(x=3-s_2\) replaces the second constraint, and substituting gives \(s_1=4-x-y=1-y+s_2\). The objective becomes \(3x+2y=9-3s_2+2y\).

**Step 4. Test optimality.** The reduced cost of \(y\) is still \(2>0\), so the vertex is not optimal. Pivoting \(y\) against the ratio \(1/1\) gives \(y=1+s_2\), \(x=3-s_2\), and objective \(11-s_2\).

**Answer.** The optimum is \(11\) at \((x,y)=(3,1)\).

**Check.** \(3\cdot 3+2\cdot 1=11\), the constraints give \(4\) and \(3\), and both reduced costs are now nonpositive.

## Theorem

A pivot replaces one basic variable by a nonbasic one and leaves the objective unchanged at the old point. If the ratio test chooses the smallest ratio, the new basic solution is feasible, and if every reduced cost is nonpositive the current vertex is optimal.

### Common mistake

Pivoting on a negative entry in the entering column. That produces a negative basic value and leaves the feasible region, so the ratio test must consider only positive entries.
