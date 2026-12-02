# Epigraphs and sublevel sets

The epigraph of a function is the set of points above its graph, and the sublevel set is the set of points where the function is at most a value. Both turn questions about a function into questions about a set. Convexity of the function is exactly convexity of the epigraph, which is the cleanest bridge between the two languages.

## Testing an epigraph point

A point belongs to the epigraph when its height is at least the function value at its horizontal coordinate. The test is one evaluation and one comparison. The epigraph of a convex function is a convex set, so a point below the graph is outside the epigraph and a segment between two points above the graph stays above it.

## Finding a sublevel set

The sublevel set at a value is found by solving the inequality that defines it. For a convex quadratic, the sublevel set is an ellipsoid whose axes come from the eigenvalues of the curvature matrix. For a linear function it is a half-space. For the absolute value it is an interval. Solving the inequality once gives the whole set, not just one point.

## Convexity through the epigraph

A function is convex exactly when its epigraph is a convex set. This equivalence is useful because set convexity has a direct midpoint test, and because it extends convexity to functions that take infinite values outside a domain. A vertical section of the epigraph is the sublevel set, so the two objects carry the same information in different directions.

The epigraph is the geometric form of convexity. It explains why sublevel sets of convex functions are convex and gives a single picture that covers constraints, objectives and duality.

## Worked example

Decide convexity of \(f(x,y)=x^2+y^2-4\) from its sublevel set.

**Step 1. Write the sublevel set at level zero.** \(f(x,y)\le 0\) means \(x^2+y^2\le 4\), a closed disk of radius \(2\).

**Step 2. Test the definition.** Take two points of the disk and a weight in \([0,1]\). The weighted combination has norm at most the weighted average of the two norms, which is at most \(2\).

**Step 3. Repeat for every level.** At level \(c\) the set is a disk of radius \(\sqrt{c+4}\) for \(c\ge -4\), and empty below.

**Answer.** Every sublevel set is a disk, and every disk is convex, consistent with \(f\) being convex.

**Check.** The epigraph is \(\{(x,y,t): t\ge x^2+y^2-4\}\), the region above a bowl. Its intersection with the plane \(y=0\) is the epigraph of a parabola, which is convex.

## Theorem

A function is convex exactly when its epigraph is a convex set, and every sublevel set of a convex function is convex. The converse of the second claim is false: quasiconvex functions have convex sublevel sets without being convex.

### Common mistake

Concluding convexity from convex sublevel sets. The function \(f(x)=x^3\) has convex sublevel sets on the line and is not convex, so the implication runs only one way.
