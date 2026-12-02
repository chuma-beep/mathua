# Branch and bound

Branch and bound explores a tree of subproblems. Each node has a relaxation bound, and a node is discarded when its bound cannot beat the best integer solution found so far. Branching splits a fractional variable into two disjoint ranges, so the tree eventually covers the integer feasible set.

## Taking a branch

Pick a variable with a fractional value in the node relaxation and create two children, one with that variable at most the floor and one with it at least the ceiling. The two children exclude the fractional point and together cover every integer possibility. Re-solving the relaxation in each child gives new bounds.

## Computing a bound

The node bound is the value of its relaxation. For a minimization, no integer solution in that subtree can be better than the bound. The global upper bound is the best integer solution found. A node whose bound is not below the global upper bound can be pruned.

## Pruning a node

A node is pruned when its relaxation is infeasible, when its bound cannot improve the incumbent, or when its relaxation is integral and improves the incumbent. Pruning by bound is the step that makes the method practical, and the quality of the bound decides how much of the tree is visited.

Branch and bound turns a relaxation into an exact algorithm. Its correctness is exhaustive division, and its speed is the quality of its bounds and the order in which nodes are explored.

## Worked example

Branch and bound "maximise \(5x+4y\) subject to \(6x+4y\le13\), \(x,y\ge0\) integers".

**Step 1. Root relaxation.** The optimum is \((0,3.25)\) with value \(13\). The incumbent is unknown, so branch on \(y\).

**Step 2. Branch \(y\le3\).** The LP optimum is \((0,3)\) with value \(12\), integral, so the incumbent becomes \(12\).

**Step 3. Branch \(y\ge4\).** The constraint \(6x\le-3\) is infeasible, so the node is pruned.

**Step 4. Test the incumbent.** No open node has a bound above \(12\), so the incumbent is optimal.

**Answer.** \(12\) at \((0,3)\), proved by the bound of the pruned sibling.

**Check.** The root bound \(13\) is above \(12\), which is why the second branch had to be examined before the result could be called optimal.

## Theorem

A node is pruned when its relaxation is infeasible, when its bound is no better than the incumbent, or when its relaxation is integral. With a finite tree, the remaining incumbent is optimal.

### Common mistake

Calling the first integral solution optimal. It is an incumbent, and every open node with a better bound can still beat it.
