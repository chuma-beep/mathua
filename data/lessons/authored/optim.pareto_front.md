# The Pareto front

The Pareto front is the set of feasible points that no other feasible point dominates. It is the answer to a multiobjective problem before a preference is chosen.

## The set

A point belongs to the front when every other point is worse in some objective. The front can be a curve, a surface or a finite set of points.

## Finding a front

A pairwise scan marks a point dominated as soon as one other point beats it. The survivors form the front, and the scan costs one comparison per pair.

## Front size

The size of the front is a property of the instance rather than of the algorithm. A front with many points offers the decision maker a rich trade-off set and a heavier presentation.

To check your understanding, test front membership, scan pairs and count front points.

The front separates the question of what is achievable from the question of what is preferred.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Find the Pareto front of \(f_1(x)=x\) and \(f_2(x)=1/x\) on \(x\in[1,4]\).

**Step 1. Check monotonicity.** \(f_1\) increases and \(f_2\) decreases, so every point trades one objective for the other.

**Step 2. Test the sample.** At \(x=1\) the vector is \((1,1)\), at \(x=2\) it is \((2,0.5)\), at \(x=4\) it is \((4,0.25)\).

**Step 3. Compare pairs.** No sample dominates another, because moving right increases \(f_1\) and decreases \(f_2\).

**Answer.** The whole curve \(x\mapsto(x,1/x)\) on \([1,4]\) is the front.

**Check.** The endpoints \((1,1)\) and \((4,0.25)\) are the extremal compromises, and every point between them is nondominated.

## Theorem

The Pareto front of a continuous bi-objective problem is the image of the set of points where the objective gradients are antiparallel, plus the boundary. For convex problems the front is convex when the objectives are convex.

### Common mistake

Reporting the front as a single point. A front is a set, and collapsing it to one design without stating the trade-off discards the information the front exists to show.
