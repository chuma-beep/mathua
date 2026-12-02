# Sensitivity ranges

A sensitivity range is the interval over which one data change leaves the optimal basis unchanged. Inside the range the shadow prices stay valid and the objective changes linearly. Outside it a different basis becomes optimal and the model must be re-solved.

## Finding an allowable range

Vary one coefficient while holding the basis fixed and require every basic variable to remain non-negative. The inequalities on the right-hand side give the range. The same computation applies to an objective coefficient, where the reduced costs must stay non-negative. The range is therefore derived, not guessed.

## Testing a coefficient change

Substitute the new coefficient and recompute the affected values. If the basis is unchanged, the shadow prices are unchanged and the new objective follows from the linear formula. If a basic variable would become negative, the change is outside the range and the test stops.

## Updating the objective

Inside the range the objective changes by the price times the change. For an objective coefficient the change is the value of the corresponding variable times the coefficient change. Both formulas are exact for a linear program and require no re-solve.

Sensitivity ranges say how far a conclusion can be pushed. They are the difference between a number that is valid and a number that is valid nearby.

## Worked example

Find the range of the objective coefficient of \(x\) that keeps \((3,1)\) optimal in "maximise \(cx+2y\) subject to \(x+y\le4\), \(x\le3\)".

**Step 1. Solve the basis.** The binding constraints are \(x+y=4\) and \(x=3\), so \(y=1\) and the value is \(3c+2\).

**Step 2. Ask when another vertex wins.** The competing vertex \((0,4)\) gives \(8\) and the vertex \((4,0)\) is infeasible because of \(x\le3\). The basis stays optimal while \(3c+2\ge8\), that is \(c\ge2\).

**Step 3. Compare with the right-side range.** The basis stays optimal while \(b\ge3\), because below that \(x=b\) is the best vertex.

**Answer.** \(c\in[2,\infty)\) and \(b\in[3,\infty)\) leave the basis unchanged.

**Check.** At \(c=2\) the two vertices tie at \(8\), which is the boundary of the range, and the basis is no longer unique.

## Theorem

Sensitivity ranges are computed from the reduced costs and the ratio test on the final tableau: a cost coefficient may vary until a reduced cost changes sign, and a right side may vary until a basic variable reaches zero. Both are exact for the stated basis and say nothing about other bases.

### Common mistake

Applying a range beyond its basis. A range describes one optimal basis, and the optimal value can remain linear or change slope once a different basis takes over.
