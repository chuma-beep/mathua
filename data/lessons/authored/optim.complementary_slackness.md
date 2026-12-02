# Complementary slackness

Complementary slackness pairs each inequality constraint with its multiplier and requires at least one of them to be zero. A constraint with positive slack has a zero price, and a positive price means the constraint is tight. The condition is necessary and sufficient for optimality together with primal and dual feasibility.

## Testing a pair

For each inequality, multiply the slack by the multiplier and check that the product is zero. A positive product means the pair is not complementary. The test is arithmetic once the slack and the multiplier are known, and it is the quickest way to confirm a claimed solution.

## Finding a complementary solution

Given an optimal basis, the multipliers come from the dual equations and the slacks from the primal values. The complementary pattern says which constraints can be tight. Solving the resulting smaller system gives the candidate, which is then checked for feasibility and optimality.

## Using a positive multiplier

A positive multiplier marks a binding constraint and measures its marginal value. A zero multiplier on a binding constraint is allowed, but a positive multiplier on a slack constraint is not. The distinction matters when a price is quoted for relaxing a constraint.

Complementary slackness is the bridge between a solution and its prices. It explains which constraints matter at the optimum and which can be ignored locally.

## Worked example

Check complementary slackness for "minimise \(x_1+2x_2\) subject to \(x_1+x_2\ge4\), \(x_1+3x_2\ge6\), \(x\ge0\)".

**Step 1. Solve the primal.** The optimum is \(x=(4,0)\) with value \(4\), because the first constraint is tighter per unit cost.

**Step 2. Solve the dual.** Maximise \(4y_1+6y_2\) subject to \(y_1+y_2\le1\) and \(y_1+3y_2\le2\). The first constraint binds, so \(y=(1,0)\) with value \(4\).

**Step 3. Pair the conditions.** Constraint 1 has zero slack and \(y_1=1>0\): consistent. Constraint 2 has slack \(6-4=2>0\) and \(y_2=0\): consistent. Variable \(x_2=0\) pairs with the tight dual constraint \(y_1+3y_2=1\le2\), which is slack, so \(x_2=0\) is allowed.

**Answer.** Every pair satisfies "slack times multiplier is zero".

**Check.** Raising \(y_2\) above \(0\) would break \(y_1+y_2\le1\) unless \(y_1\) fell, and the value would drop.

## Theorem

Primal and dual optimal solutions are complementary exactly when, for every constraint, the slack and the multiplier cannot both be positive, and for every variable, the value and the reduced cost cannot both be positive. Together with feasibility, these conditions are sufficient for optimality in a linear program.

### Common mistake

Reversing the pairing. A tight constraint allows a positive multiplier; it does not require one, and a zero multiplier on a tight constraint is common when the constraint is redundant.
