# Coordinate descent

Coordinate descent moves along one coordinate at a time, holding the others fixed. Each subproblem is one-dimensional, often with a closed-form solution, so the method is cheap per step and easy to implement. It can stall at a point that is minimal along every coordinate and yet not a local minimum.

## Taking a coordinate step

Fix every variable except one, then minimize the resulting one-dimensional function. For a quadratic the minimizer is minus the partial derivative divided by the diagonal curvature. Update that coordinate only, then move to the next. The objective never increases, which gives the method its stability.

## Choosing the next coordinate

Cyclic order is the simplest rule and the easiest to analyse. A greedy rule picks the coordinate with the largest partial derivative, which usually reduces the objective faster. Random order avoids the worst cycles and is common in large-scale settings. The choice changes the speed, not the fixed points.

## Testing a coordinate minimum

A point is coordinate-minimal when every partial derivative is zero, provided each one-dimensional subproblem is smooth. When a subproblem is nonsmooth, the test uses the subdifferential of that coordinate instead. Coordinate minimality is weaker than stationarity in the full gradient sense only in the nonsmooth case; for smooth functions the two coincide.

Coordinate descent turns a multivariate problem into a sequence of scalar ones. Its simplicity is real, and so is its weakness when coordinates interact strongly.

## Worked example

Run two sweeps of coordinate descent on \(f(x,y)=x^2+4xy+5y^2\) from \((1,1)\).

**Step 1. Fix \(y=1\).** \(f(x,1)=x^2+4x+5\), minimised at \(x=-2\), with value \(1\).

**Step 2. Fix \(x=-2\).** \(f(-2,y)=4-8y+5y^2\), minimised where \(-8+10y=0\), so \(y=0.8\), with value \(0.8\).

**Step 3. Sweep again.** Fixing \(y=0.8\) gives \(x=-1.6\), and fixing \(x=-1.6\) gives \(y=0.64\).

**Answer.** The iterates \((-2,1)\to(-2,0.8)\to(-1.6,0.8)\to(-1.6,0.64)\) approach the true minimiser \((0,0)\) along a zigzag.

**Check.** Each coordinate step never increases \(f\), and the limit is \((0,0)\), where both partial derivatives vanish.

## Theorem

If \(f\) is continuously differentiable and convex, every limit point of coordinate descent is a minimiser. Without convexity the method can stall at a point where each coordinate direction is individually optimal, as \(f(x,y)=xy+x^2y^2\) shows at the origin.

### Common mistake

Assuming coordinate-wise optimality is global optimality. A point can be best along every axis and still be improved along a diagonal.
