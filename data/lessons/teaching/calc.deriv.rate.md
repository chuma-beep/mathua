# Average and instantaneous rates of change

This lesson develops average and instantaneous rates of change through three connected ideas. Work through the sections in order and check each example before moving on.

## Average rate over an interval

The average rate of change over an interval is the change in output divided by the change in input. It is the slope of the secant line through the two endpoints.

The average rate ignores what happens between the endpoints. Two functions can share an average rate over an interval while behaving very differently inside it.

Units matter. If the output is a distance and the input is a time, the average rate is a speed. Label the units in the final answer.

## Instantaneous rate at a point

The instantaneous rate is the limit of average rates as the interval shrinks toward the point. It is the derivative at that point.

Geometrically it is the slope of the tangent line. Physically it is the speed at an instant, or the marginal cost at a production level.

A positive instantaneous rate means the output is increasing at that moment. A negative rate means it is decreasing. A zero rate means the tangent is horizontal.

## Comparing the two rates

The average rate and the instantaneous rate agree for a linear function. For a nonlinear function they generally differ, and the difference carries information about curvature.

The mean value theorem guarantees that some interior point has an instantaneous rate equal to the average rate over the interval, under the usual continuity and differentiability hypotheses.

In applications, report both rates when the distinction matters. A driver may have an average speed of sixty but an instantaneous speed above the limit.

## Theorem (Average and instantaneous rates)

For a function \(s(t)\), the average rate on \([a,b]\) is
\[
\frac{s(b)-s(a)}{b-a},
\]
and the instantaneous rate at \(a\) is \(s'(a)\). The average rate is the slope of the secant line and the instantaneous rate is the slope of the tangent line, so the instantaneous rate is the limit of average rates over shrinking intervals.

## Proof

By definition,
\[
s'(a)=\lim_{h\to0}\frac{s(a+h)-s(a)}{h}.
\]
The quotient inside the limit is the average rate on \([a,a+h]\). Hence the instantaneous rate is the limit of average rates as the interval length tends to zero, and it equals the tangent slope by the definition of the derivative.

## Worked example

A falling object has height \(s(t)=t^2\) metres after \(t\) seconds. Its average velocity on \([2,5]\) is
\[
\frac{25-4}{5-2}=7\ \text{m/s},
\]
while its instantaneous velocity at \(t=3\) is \(s'(3)=2(3)=6\ \text{m/s}\).

**Answer.** Average velocity \(7\ \text{m/s}\) on \([2,5]\); instantaneous velocity \(6\ \text{m/s}\) at \(t=3\).

**Check.** On the small interval \([3,3.01]\) the average is \((3.01^2-9)/0.01=6.01\), close to \(6\). As the interval shrinks the averages approach the instantaneous value.

### Common mistake

The average rate is not the derivative at the midpoint. For \(s(t)=t^2\) on \([2,5]\) the average is \(7\), while \(s'(3.5)=7\) happens to match here only because \(t^2\) is quadratic. For a cubic the midpoint derivative and the secant slope differ.
