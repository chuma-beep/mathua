# Piecewise linear interpolation

Piecewise linear interpolation joins consecutive data points with straight segments. It is simple, local and easy to evaluate.

## Between two nodes

On an interval between \((x_0,y_0)\) and \((x_1,y_1)\), the interpolant is the straight line through the endpoints.

The midpoint value is the average of the endpoint values. This follows from linearity.

The formula is the same as point-slope form with the segment slope.

## Slope on a segment

The slope is \((y_1-y_0)/(x_1-x_0)\). It is constant on the segment and can change abruptly at a node.

A large slope change means a visible corner. Piecewise linear interpolation is continuous but not differentiable at the nodes.

The slope is a difference quotient, so it is exact for the linear segment.

## Finding the interval

To evaluate at a query point, first locate the interval that contains it. The left endpoint identifies the segment.

The interpolant is local: changing one data value affects only the two adjacent segments.

A binary search makes interval lookup fast when there are many nodes.

## Theorem (piecewise linear error is second order)

On $[x_i,x_{i+1}]$ with $h=x_{i+1}-x_i$, linear interpolation satisfies
$$|f(x)-p(x)|\le\frac{h^2}{8}\max_{[x_i,x_{i+1}]}|f''|.$$

## Proof

On one interval write $f(t)=p(t)+\frac{f''(\xi_t)}{2}(t-x_i)(t-x_{i+1})$ by the error formula with $n=1$. The quadratic factor has magnitude at most $h^2/4$, since its maximum is at the midpoint where it equals $-h^2/4$. Combining gives the bound.

## Worked example

**Step 1.** Interpolate $\sin x$ on $[0,\pi/2]$ with one interval.
**Step 2.** $h=\pi/2=1.5708$, $\max|f''|=1$, so the bound is $h^2/8=0.3084$.
**Step 3.** At the midpoint the actual error is $1-2/\pi\cdot\frac{\sqrt2}{2}$... computed directly, $p(\pi/4)=0.5(0+1)=0.5$ and $\sin(\pi/4)=0.7071$, error $0.2071$.

**Answer.** error $0.2071$ against the bound $0.3084$.

**Check.** Halving $h$ should quarter the error: with two intervals the midpoint value is $0.5(\sin0+\sin\pi/4)=0.3536$ at $\pi/8$, against $\sin(\pi/8)=0.3827$, error $0.0291$, about $1/7$ of the coarse error.

### Common mistake

assuming the error is first order in $h$; the factor $h^2$ is what makes refinement worthwhile.
