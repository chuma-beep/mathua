# Hermite Interpolation

## Matching Values and Slopes

Hermite interpolation matches both the value and the derivative of a function at each node. Two nodes therefore supply four conditions, enough to determine a cubic polynomial uniquely.

The extra derivative information makes the interpolant follow the local direction of the data instead of merely passing through the points. That is why Hermite curves look smooth at joins in computer graphics and in motion planning.

The data are written as repeated nodes in a divided-difference table. Repeating a node lets the table encode a derivative in the same framework used for ordinary interpolation.

## Divided Differences with Repetition

The divided-difference table is built exactly as before, except that a repeated node uses the derivative in place of the usual quotient. Each repetition raises the order of the derivative that can be matched.

For two nodes with one derivative each, the table has four entries along the diagonal. The resulting polynomial has degree at most three and reproduces all four conditions.

The error term contains a product over the nodes, with each node appearing as many times as the number of conditions imposed there. This explains why derivative information improves accuracy near the nodes.

## Error and Examples

The interpolation error is proportional to the next derivative of the function and to the product of the distances to the nodes. Repeating a node effectively squares its distance factor, which usually reduces the error nearby.

A common example matches position and velocity at the start and end of an interval. The cubic that results is the same curve used for smooth camera paths and keyframe animation.

Hermite interpolation is also the building block of cubic splines. A spline adds continuity of second derivatives across the joins, which turns a collection of local Hermite pieces into a globally smooth curve.

## Theorem (Hermite interpolation matches values and slopes)

Given nodes $x_i$ with values $f(x_i)$ and derivatives $f'(x_i)$, there is a unique polynomial of degree at most $2n+1$ matching all of them, given by the Hermite formula or by the divided-difference table with each node repeated.

## Proof

Count the conditions: $n+1$ nodes give $2n+2$ data, and a polynomial of degree $2n+1$ has $2n+2$ coefficients, so the linear system is square. Its homogeneous version has a polynomial with double zeros at each node, hence divisible by $\prod(x-x_i)^2$ of degree $2n+2$; a polynomial of degree at most $2n+1$ with that factor must be zero, so the system is nonsingular and the solution unique.

## Worked example

**Step 1.** Fit $f(0)=0$, $f'(0)=1$, $f(1)=1$, $f'(1)=0$ with a cubic $ax^3+bx^2+cx+d$.
**Step 2.** $d=0$, $c=1$; then $a+b+1=1$ and $3a+2b+1=0$.
**Step 3.** Solving: $a+b=0$ and $3a+2b=-1$ give $a=-1$, $b=1$.

**Answer.** $p(x)=-x^3+x^2+x$.

**Check.** $p(0)=0$, $p'(0)=1$, $p(1)=1$, $p'(1)=-3+2+1=0$.

### Common mistake

matching the values but not the slopes, which gives the interpolating cubic rather than the Hermite one and loses the tangency.
