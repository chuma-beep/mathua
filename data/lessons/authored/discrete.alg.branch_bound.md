# Branch-and-bound search

Branch and bound searches for an optimum by branching on decisions and bounding the best value any completion of a node can achieve. A node is discarded when its bound cannot beat the incumbent.

## Bounding

Each node carries an optimistic bound: the best value reachable if every remaining choice went perfectly. A relaxation such as ignoring a constraint supplies one.

## Pruning by bound

Keep an incumbent, the best known feasible solution. A node whose bound is no better than the incumbent cannot contain a better solution and is discarded.

## Branching order

Exploring the most promising child first raises the incumbent early, which prunes more of the remaining tree.

To check your understanding, build an optimistic bound, keep the best feasible value and order children by bound.

Branch and bound is exact, unlike a heuristic, because the bound is optimistic. If it is wrong in the unsafe direction the search can discard the true optimum.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a valid bound preserves optimality)

Suppose a minimisation problem is searched by branching on partial assignments, and each node carries a lower bound on the cost of any completion. If a node's bound is not smaller than the cost of the best solution already found, then pruning that node cannot discard the optimum.

## Proof

Every complete solution below a node has cost at least the node's bound, by the defining property of the bound. If the bound is at least the incumbent cost $c^*$, then every completion below the node costs at least $c^*$, so none of them can improve on the incumbent. Pruning therefore removes only solutions that cannot beat $c^*$, and since the incumbent is itself a feasible solution, the optimum survives. Bounds that are valid also make the algorithm terminate, because the tree is finite.

## Worked example

Maximise $10x_1+7x_2+4x_3$ subject to $3x_1+2x_2+2x_3\le 5$ with $x_i\in\{0,1\}$; branch on $x_1$ first.

**Step 1.** Root LP relaxation: the best ratio is $x_1$ at $10/3\approx3.33$ per unit, so fill $x_1=1$, remaining capacity 2, then $x_2=1$ uses it: LP bound $17$ at $(1,1,0)$, which is integral, and no branch is needed for the upper bound. Take the incumbent $17$.

**Step 2.** To see pruning in action, force $x_1=0$. The relaxation now fills $x_2=1$ ($2$ units) and then half of $x_3$ ($1$ unit): bound $7+2=9<17$, so the whole subtree is pruned.

**Step 3.** Force $x_1=1$, $x_3=1$: capacity used $3+2=5$, $x_2=0$, value $14<17$, pruned by the bound.

**Answer.** The optimum is $17$ at $(1,1,0)$, reached without enumerating the eight feasible points.

**Check.** Enumerating all feasible points confirms $17$ is maximal: $(1,1,0)$ gives 17, $(1,0,1)$ gives 14, $(0,1,1)$ gives 11, and every single-item solution is $10,7,4$.

### Common mistake

A bound that is not valid, for instance the value of a relaxed problem rounded up or a heuristic estimate, can prune the optimum. Bounds must be proved to be optimistic (upper bounds for maximisation, lower for minimisation).
