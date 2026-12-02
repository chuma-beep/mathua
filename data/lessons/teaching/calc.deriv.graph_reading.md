# Reading derivatives from a graph

This lesson develops reading derivatives from a graph through three connected ideas. Work through the sections in order and check each example before moving on.

## Slope and sign from a graph

The derivative at a point is the slope of the tangent line there. A graph that rises from left to right has a positive derivative on that interval.

A graph that falls has a negative derivative. A horizontal tangent gives a zero derivative. Estimate the slope from a grid by choosing two points on the tangent line.

The sign of the derivative is easier to read than its exact value. Use the sign first to locate increasing and decreasing intervals.

## Turning points and extrema

A local maximum occurs where the derivative changes from positive to negative. A local minimum occurs where it changes from negative to positive.

A zero derivative alone does not guarantee an extremum. The sign change is the decisive evidence. A flat inflection point has zero derivative without a sign change.

Count the sign changes on a derivative graph to count the extrema. This is often faster than computing and testing every critical point.

## Relating the graphs of f and f prime

Where the graph of f is steep, the graph of its derivative is far from the horizontal axis. Where f is flat, the derivative is close to zero.

A local extremum of f corresponds to a zero of the derivative. An inflection point of f corresponds to an extremum of the derivative, not necessarily a zero.

Sketch the derivative beneath the original graph and align the features vertically. The exercise builds the habit of reading one graph through another.

## Theorem (Reading monotonicity from the derivative graph)

Let \(f\) be continuous on an interval and differentiable on its interior. If \(f'(x)>0\) throughout, then \(f\) is strictly increasing; if \(f'(x)<0\) throughout, then \(f\) is strictly decreasing. Consequently the sign chart of \(f'\) locates the intervals on which \(f\) rises and falls, and a change of sign of \(f'\) at an interior point marks a local extremum.

## Proof

Take \(x<y\) in the interval. The mean value theorem gives \(c\in(x,y)\) with
\[
f(y)-f(x)=f'(c)(y-x).
\]
If \(f'>0\) then \(f(y)>f(x)\), so \(f\) is strictly increasing; if \(f'<0\) then \(f(y)<f(x)\). For the extremum claim, a change from positive to negative makes \(f\) increase up to the point and decrease after it, which is a local maximum; the opposite change gives a local minimum.

## Worked example

The graph of \(f'\) is the parabola \(f'(x)=(x-1)(x-3)=x^2-4x+3\). It is positive for \(x<1\), negative for \(1<x<3\) and positive for \(x>3\).

**Answer.** \(f\) increases on \((-\infty,1)\), decreases on \((1,3)\) and increases on \((3,\infty)\); it has a local maximum at \(x=1\) and a local minimum at \(x=3\).

**Check.** At \(x=0\) the sign is positive, so \(f\) rises into \(x=1\); at \(x=2\) the sign is negative, so \(f\) falls away from \(x=1\). That is a maximum, as claimed.

### Common mistake

The graph being read is the graph of \(f'\), not of \(f\). A positive height of \(f'\) means \(f\) is rising, not that \(f\) is positive. Another error is to call every zero of \(f'\) an extremum: without a sign change, as with \(f'(x)=x^2\) at \(0\), the function merely flattens.
