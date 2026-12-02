# Non-dominated sorting

Non-dominated sorting assigns each point a front number. The first front is the Pareto front, and later fronts are the best of what remains.

## Fronts

Remove the first front and sort the rest again. Repeating the removal partitions every point by how many layers separate it from the front.

## The first front

A point is in the first front when no other point dominates it. Ties are allowed, so the front can hold points that do not dominate each other.

## Later fronts

A point in the second front is dominated only by points in the first. The front number is therefore a measure of how far a point is from optimality.

To check your understanding, remove a front, identify front one and assign a front number.

Sorting into fronts turns a partial order into a ranking that a selection operator can use.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Sort \((1,4)\), \((2,3)\), \((3,1)\), \((2,2)\), \((4,4)\) into fronts.

**Step 1. Find the first front.** \((1,4)\), \((2,3)\), \((3,1)\) and \((2,2)\) are each unbeaten within the set.

**Step 2. Remove them.** Only \((4,4)\) remains, and it is dominated by \((2,3)\) since \(2\le4\) and \(3\le4\).

**Step 3. Assign ranks.** The first four get rank \(1\), and \((4,4)\) gets rank \(2\).

**Answer.** Front 1 is \(\{(1,4),(2,3),(3,1),(2,2)\}\) and front 2 is \(\{(4,4)\}\).

**Check.** Within front 1 no pair dominates another, which is the definition of a front; across fronts domination is possible, which is why rank orders them.

## Theorem

Repeatedly removing the nondominated layer partitions any finite set into fronts with the property that every point of front \(k\) is dominated by some point of an earlier front. The running time is \(O(MN^2)\) for \(N\) points and \(M\) objectives.

### Common mistake

Comparing points only within a front when selecting. Selection pressure comes from rank first and spread second, and a single front can be crowded along one objective.
