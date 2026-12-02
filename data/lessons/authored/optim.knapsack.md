# The knapsack problem

The knapsack problem chooses items with weights and values to maximize total value under a weight capacity. It is the standard integer program with a single constraint, and its fractional relaxation is solved by taking items in value-per-weight order. The difference between the fractional and integer answers is the integrality gap of the instance.

## Solving a small instance

For a few items, enumerate the subsets that fit the capacity and take the largest value. The enumeration is finite and exact, and it exposes the trade-off between value and weight. For larger instances, dynamic programming over capacities replaces the enumeration.

## Reading a DP table

The table has one row per item and one column per capacity. Each entry is the best value using the items so far within that capacity. The recurrence either skips the item or takes it and adds the value from the row above at the reduced capacity. The final entry is the optimum.

## Testing a fractional bound

Sort items by value per unit weight, take whole items until the capacity is nearly full and then take a fraction of the next. The result is the LP relaxation optimum and an upper bound on the integer optimum. The gap to the best integer solution measures how much the indivisibility costs.

The knapsack is small enough to solve by hand and rich enough to show relaxation, dynamic programming and the integrality gap in one model.

## Worked example

Maximise the value of items with weights \(2,3,4,5\) and values \(3,4,5,8\) in a knapsack of capacity \(7\).

**Step 1. Build the table.** Let \(V(c)\) be the best value at capacity \(c\). Start \(V(0)=0\).

**Step 2. Add items one at a time.** With the first item, \(V(2..7)=3\). Adding the second, \(V(5)=7\) and \(V(7)=7\). Adding the third, \(V(6)=8\) and \(V(7)=9\). Adding the fourth, \(V(7)=11\) via the weight-\(2\) item and the weight-\(5\) item.

**Step 3. Read the optimum.** The best value is \(11\).

**Answer.** Take the items of weight \(2\) and \(5\), total weight \(7\) and value \(11\).

**Check.** The other full-capacity pair, weights \(3\) and \(4\), gives \(9\), and no triple fits.

## Derivation

The recurrence \(V(c)=\max\{V(c),v_i+V(c-w_i)\}\) considers each item once and either leaves it out or places it in a remaining capacity. The table has one row per item and one column per capacity, so the work is \(O(nC)\) and the answer is the last entry.

### Common mistake

Using the greedy ratio. The value-to-weight ratio ordering fails on this instance: taking weight \(2\) then weight \(4\) fills \(6\) and blocks the better combination.
