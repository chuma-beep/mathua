# Crowding distance

Crowding distance measures how isolated a point is along a front. Selection uses it to keep the front spread out.

## Neighbours

Sort the front by one objective and look at the points on either side. The gap to the neighbours is the contribution of that objective.

## The distance

Sum the normalised neighbour gaps over the objectives. A large distance means the point sits in a sparse region of the front.

## Boundary points

The smallest and largest point in each objective receive an infinite distance. They are always kept, because they anchor the extent of the front.

To check your understanding, sort by an objective, normalise gaps and identify an extreme.

Crowding distance is diversity measured on the front itself.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compute crowding distance for \((0,1)\), \((1,0.9)\), \((2,0.5)\), \((4,0.4)\) sorted by \(f_1\).

**Step 1. Normalise the ranges.** \(f_1\) spans \(4\) and \(f_2\) spans \(0.6\).

**Step 2. Boundary points.** The first and last get infinite distance, so they are always kept.

**Step 3. Interior points.** For \((1,0.9)\) the distance is \((2-0)/4+(1-0.4)/0.6=0.5+1=1.5\). For \((2,0.5)\) it is \((4-1)/4+(0.9-0.4)/0.6=0.75+0.833=1.583\).

**Answer.** \((2,0.5)\) is the most crowded of the two interior points and survives first when trimming.

**Check.** The largest gaps in either objective dominate the sum, which is why sparse regions are preserved.

## Theorem

Crowding distance approximates the perimeter of the cuboid spanned by a point's neighbours in objective space. Keeping points in sparse regions together with nondominated sorting is the NSGA-II selection rule, and it maintains spread without a set of weights.

### Common mistake

Using raw objective values without normalising. A objective measured in thousands then dominates the distance completely, and the spread collapses onto one axis.
