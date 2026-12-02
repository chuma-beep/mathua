# Slopes of normal lines

A normal line is perpendicular to the tangent line at a point. Its slope is the negative reciprocal of the tangent slope.

## The tangent slope

The derivative gives the tangent slope. For \(f(x)=x^2\), the slope at \(x=a\) is \(2a\).

For \(f(x)=x^3\), the slope at \(x=a\) is \(3a^2\).

Evaluate the derivative at the point of tangency, not at a nearby point.

## The negative reciprocal

Perpendicular slopes multiply to -1. If the tangent slope is \(m\), the normal slope is \(-1/m\).

A horizontal tangent has a vertical normal, and a vertical tangent has a horizontal normal.

The negative reciprocal is undefined when the tangent slope is zero, which is exactly the vertical-normal case.

## Writing the normal line

Use point-slope form with the point of tangency and the normal slope. The normal passes through the same point as the tangent.

The normal is not the tangent. Confusing the two is the most common error in this topic.

A quick sketch shows the right angle and catches a sign error in the slope.

## Theorem (The normal line to a graph)

Let \(f\) be differentiable at \(a\) with \(f'(a)\neq 0\). The normal line to \(y=f(x)\) at \((a,f(a))\) has slope
\[
m_{\perp}=-\frac{1}{f'(a)}
\]
and equation
\[
y-f(a)=-\frac{1}{f'(a)}(x-a).
\]
It is perpendicular to the tangent line, whose slope is \(f'(a)\). If \(f'(a)=0\), the normal line is vertical, \(x=a\).

## Proof

The tangent line has direction vector \((1,f'(a))\), since a unit step in \(x\) changes \(y\) by the slope. The normal line has direction vector \((1,m)\). Two lines are perpendicular exactly when their direction vectors have zero dot product:
\[
(1,f'(a))\cdot(1,m)=1+f'(a)m=0.
\]
When \(f'(a)\neq0\) this gives \(m=-1/f'(a)\). When \(f'(a)=0\), the tangent is horizontal and the perpendicular through the point is the vertical line \(x=a\).

## Worked example

Find the normal line to \(y=x^2\) at \((2,4)\). The derivative is \(2x\), so the tangent slope is \(4\) and the normal slope is \(-1/4\). The line is
\[
y-4=-\frac{1}{4}(x-2).
\]

**Answer.** \(y=4.5-\frac{x}{4}\), the line through \((2,4)\) with slope \(-1/4\).

**Check.** The tangent line is \(y=4x-4\). Multiplying the slopes gives \(4\cdot(-1/4)=-1\), so the two lines are perpendicular, as required.

### Common mistake

The normal slope is not \(f'(a)\) and not \(1/f'(a)\). Using the reciprocal without the minus sign gives a line that is not perpendicular for any nonzero slope other than zero. A second error is to forget the vertical case when the tangent is horizontal.
