# Cutting planes

A cutting plane is an inequality that every integer feasible point satisfies and that the current fractional relaxation solution violates. Adding cuts tightens the relaxation without removing integer points. Repeating the process moves the relaxation optimum toward the integer hull.

## Testing a cut

Evaluate the cut at the current relaxation solution. If the left side violates the inequality, the cut separates that point. Then check that no integer feasible point violates it, which is what makes the cut valid. A cut that separates but is invalid can remove the true optimum.

## Adding a valid inequality

A valid inequality can come from a logical implication of the model, from rounding a constraint with integer coefficients or from a known family such as cover inequalities. It is added to the relaxation and the linear program is re-solved. The objective value can only improve for a minimization.

## Deciding whether a cut is violated

Compute the left side minus the right side at the candidate point. A positive difference for a less-than-or-equal cut means violation. The size of the difference measures how deep the cut cuts, and a tiny violation may be numerical noise rather than a useful cut.

Cuts are how a solver learns global facts about the integer set. They reduce the tree that branch and bound would otherwise have to explore.

## Worked example

Strengthen "maximise \(3x+2y\) subject to \(2x+2y\le5\), \(x,y\ge0\) integers" with a cut.

**Step 1. Solve the relaxation.** The optimum is \((2.5,0)\) with value \(7.5\).

**Step 2. Derive a valid cut.** Since \(x+y\le2.5\) and \(x+y\) is integral at every integer point, \(x+y\le2\) is valid and excludes \((2.5,0)\).

**Step 3. Re-solve.** With the cut, the optimum is \((2,0)\) with value \(6\), already integral.

**Answer.** The integer optimum is \(6\), obtained after one cut.

**Check.** \((1,1)\) gives \(5\) and \((0,2)\) gives \(4\), both below \(6\), and the cut removes no integer point.

## Theorem

A cut is valid when every integer feasible point satisfies it. Adding valid cuts preserves all integer solutions and shrinks the relaxation, so a sequence of cuts either proves optimality or eventually forces an integral vertex.

### Common mistake

Cutting with an inequality that holds only at the current LP optimum. A cut must hold at every integer feasible point, or it deletes the true answer along with the fractional one.
