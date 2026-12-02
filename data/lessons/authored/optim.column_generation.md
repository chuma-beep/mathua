# Column generation

Column generation solves a program with too many columns to write down. A restricted master carries a few columns and a pricing problem finds the next useful one.

## Too many columns

The full program has one variable for every member of a huge set. Most of those variables are zero at the optimum, so only a few need to exist.

## The pricing problem

The dual of the restricted master supplies prices. Pricing looks for the column with the most negative reduced cost under those prices.

## The restricted master

The master holds the columns found so far and is solved to optimality each round. It grows by one column per improving price until none is negative.

To check your understanding, take the column's cost, compare the reduced costs and count the columns added.

Pricing is where the structure of the application enters. A fast pricing oracle is what makes the method practical.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Stock length \(10\). Item A has width \(3\) and demand \(6\); item B has width \(4\) and demand \(4\). A pattern is a vector \((a,b)\) with \(3a + 4b \le 10\).

**Step 1.** Start with two patterns, \(p_1 = (3,0)\) and \(p_2 = (0,2)\). The restricted master is \(\min p + q\) subject to \(3p \ge 6\) and \(2q \ge 4\), so \(p = 2\), \(q = 2\), value \(4\).

**Step 2.** The duals are read from the tight rows: \(3y_A = 1\) gives \(y_A = 1/3\), and \(2y_B = 1\) gives \(y_B = 1/2\).

**Step 3.** Price every pattern by solving \(\max \tfrac13 a + \tfrac12 b\) subject to \(3a + 4b \le 10\). The candidates score \(1\) for \((3,0)\), \(1\) for \((0,2)\) and \(\tfrac23 + \tfrac12 = \tfrac76\) for \((2,1)\).

**Step 4.** The pattern \((2,1)\) has reduced cost \(1 - \tfrac76 = -\tfrac16 < 0\), so it enters the master.

**Step 5.** The enlarged master is \(\min p + q + r\) subject to \(3p + 2r \ge 6\) and \(2q + r \ge 4\). Taking \(r = 3\), \(q = \tfrac12\), \(p = 0\) gives value \(\tfrac72 = 3.5\), better than \(4\).

**Step 6.** Re-solve the pricing at the new duals \(y_A = \tfrac14\), \(y_B = \tfrac12\). The best score is \(\max\{0.75, 1.0, 1.0\} = 1\), so every reduced cost is non-negative and no column improves the master.

**Answer.** Value \(3.5\), from three of pattern \((2,1)\) and half of pattern \((0,2)\).

**Check.** Supply is A: \(2 \cdot 3 = 6\) and B: \(3 \cdot 1 + 0.5 \cdot 2 = 4\), both demands met exactly, at cost \(3 + 0.5 = 3.5\). The fractional quantity is expected; integrality needs a separate rounding or branch step.

## Derivation

The full master has one variable per feasible pattern and there are exponentially many, but its dual has only as many rows as there are items. A column with reduced cost \(1 - y^\top(\text{pattern})\) can improve the master, so the pricing problem searches all patterns for the largest \(y^\top(\text{pattern})\) subject to the width limit, a knapsack solved by dynamic programming over the widths. When the best score is at most one, no excluded pattern can lower the restricted optimum, and by LP duality the restricted problem and the full problem have the same value. The generated columns accumulate, so the master grows only where the data demand it.

### Common mistake

Declaring optimality as soon as the restricted master stops changing. The stopping test is on the pricing problem: with a negative reduced cost still available anywhere in the pattern set, the reported value is an upper bound, not the optimum.
