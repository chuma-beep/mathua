# Shadow prices

A shadow price is the rate at which the optimal objective changes when a constraint's right-hand side increases by one unit. It equals the corresponding dual variable at optimality, and it is valid only while the optimal basis stays the same. Shadow prices are the economic reading of a dual solution.

## Reading a shadow price

Take the multiplier of the constraint in the optimal dual solution. Its sign follows the convention of the primal form, and its magnitude is the change per unit of right-hand side. A zero price means the constraint is not binding at the current optimum.

## Estimating a constraint change

For a small change within the allowable range, the new objective is approximately the old objective plus the price times the change. The estimate is exact for linear programs inside the range and approximate for nonlinear problems. Outside the range the basis changes and the price no longer applies.

## Comparing two prices

Two constraints can be ranked by their prices, and the larger price identifies the relaxation that buys more objective per unit. A price comparison is only meaningful within the same range and the same units. Converting units before comparing avoids a common modelling misstatement.

Shadow prices turn a solved model into advice. They say which constraint to relax first and how much a relaxation is worth, provided the range is respected.

## Worked example

Find the shadow price of the constraint \(x+y\le b\) in "maximise \(3x+2y\) subject to \(x+y\le b\), \(x\le3\), \(x,y\ge0\)" at \(b=4\).

**Step 1. Solve at \(b=4\).** The optimum is \((3,1)\) with value \(11\).

**Step 2. Solve at \(b=5\).** The optimum is \((3,2)\) with value \(13\).

**Step 3. Take the difference.** One extra unit of \(b\) buys \(2\) units of objective.

**Answer.** The shadow price is \(2\), and it stays \(2\) while the basis does not change.

**Check.** At \(b=6\) the optimum is \((3,3)\) with value \(15\), again a gain of \(2\).

## Derivation

The optimal value as a function of the right side is the dual function evaluated at the optimal multipliers, and for a linear program that function is piecewise linear with slope \(y_i\). The shadow price is therefore the multiplier of the constraint, which is why it appears in the dual solution.

### Common mistake

Reading the shadow price as the value of relaxing the constraint by any amount. It is a local rate, valid only inside the sensitivity range, and beyond that range the basis changes and the rate changes with it.
