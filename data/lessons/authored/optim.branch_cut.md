# Branch and cut

Branch and cut combines branch and bound with cutting planes. Cuts tighten the relaxation at each node, and branching splits the remaining region when the relaxation is still fractional.

## The loop at a node

The node relaxation is solved, then valid inequalities that the fractional solution violates are added and the relaxation is re-solved. The loop stops when no violated cut is found.

## The bound

The relaxed value is a bound for every integer point in the node's region. Pruning happens when that bound is worse than the best known integer solution, so tighter cuts prune sooner.

## Separation

A cut is useful only if it can be found without enumerating the integer points. Separation routines are heuristics for finding a violated inequality, and their strength determines the practical speed of the solver.

To check your understanding, solve the relaxation, bound the node region and find a violated inequality.

Branch and cut is branch and bound with a relaxation that keeps improving at each node, and separation is the engine that makes the improvement cheap.

## Worked example

Maximise \(5x + 4y\) subject to \(6x + 4y \le 13\), \(x, y \ge 0\) integer.

**Step 1.** The LP relaxation has its optimum at \(x = 13/6 \approx 2.167\), \(y = 0\), with value \(10.833\).

**Step 2.** Add the valid cut \(x \le 2\), which every integer feasible point satisfies because \(6x \le 13\) forces \(x \le 2\). The LP becomes \(\max 5x+4y\) with \(6x+4y\le13\) and \(x\le2\), whose optimum is \(x = 2\), \(y = 0.25\), value \(11\).

**Step 3.** Branch on \(y\). With \(y \le 0\), the point \((2,0)\) gives value \(10\). With \(y \ge 1\), the constraint gives \(6x \le 9\), so \(x \le 1.5\), and the best is \(x = 1\), \(y = 1\) with value \(9\).

**Answer.** The optimum is \(x = 2\), \(y = 0\) with value \(10\).

**Check.** Both branches are exhausted and the incumbent \(10\) dominates the bound \(9\) of the other branch, so the tree is closed.

## Derivation

Branch and cut combines two ways of strengthening a relaxation. Branching splits a fractional solution into disjoint subproblems, and cutting adds an inequality that every integer feasible point satisfies but the current fractional optimum does not. The bound from each node is the LP value of its relaxation, and pruning removes a node when its bound cannot beat the incumbent. Termination follows because the tree is finite for a bounded integer program and every cut is valid, so no integer point is ever excluded.

### Common mistake

Adding a cut that is valid only at the current node. A cut must hold for every integer point of the original feasible set; a node-specific inequality can cut off the true optimum in a sibling branch.
