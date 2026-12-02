# Convexity and Jensen's Inequality

**Convex function:** a function whose graph lies below every chord between two of its points; equivalently, one with a nonnegative second derivative, and it satisfies Jensen's inequality.

## Two faces of convexity

A function is convex when the straight chord joining any two points of its graph lies above the graph between them. For a twice-differentiable function this is equivalent to a nonnegative second derivative everywhere on the interval, so the slope never decreases. Convexity is preserved by addition and by multiplication by a positive constant, and the sum of a convex and a linear function is convex. The two descriptions, geometric and analytic, are used interchangeably, and each is easier in different problems.

## Jensen's inequality

Jensen's inequality generalises the chord condition to more than two points: for a convex function and weights that sum to one, the value at the weighted average is at most the weighted average of the values. For two points with weights one half each this is exactly the midpoint of the chord lying above the graph. The inequality is reversed for concave functions, and equality holds only where the function is linear. It is the standard tool for proving inequalities about means and for bounding expectations of convex functions.

## Subgradients and uses

A convex function on an open interval is continuous but need not be differentiable everywhere, as the absolute value shows at zero; where it is differentiable the derivative is increasing. This monotone derivative is what makes convex optimisation tractable, because a zero derivative, where one exists, is a global minimum. Jensen's inequality and convexity together explain why averaging a convex cost is cheaper than costing the average, which is the intuition behind many risk and optimisation results.

## Theorem (Jensen's inequality)

Let \(f\) be convex on an interval containing \(x_{1},\dots,x_{n}\), and
let \(\lambda_{1},\dots,\lambda_{n}\ge 0\) with
\(\sum_{i=1}^{n}\lambda_{i}=1\). Then
\[
f\left(\sum_{i=1}^{n}\lambda_{i}x_{i}\right)
\le\sum_{i=1}^{n}\lambda_{i}f(x_{i}).
\]

## Proof

For two points, convexity says exactly that
\[
f\bigl((1-\lambda)x+\lambda y\bigr)\le(1-\lambda)f(x)+\lambda f(y)
\]
for \(0\le\lambda\le1\). Suppose the inequality holds for \(n-1\) weights.
Write \(\mu=\lambda_{1}+\cdots+\lambda_{n-1}\). If \(\mu=0\) the claim is
trivial. Otherwise set \(\lambda_{i}'=\lambda_{i}/\mu\) for \(i<n\), so these
weights sum to \(1\), and put \(z=\sum_{i<n}\lambda_{i}'x_{i}\). Then
\[
\sum_{i=1}^{n}\lambda_{i}x_{i}=\mu z+\lambda_{n}x_{n},
\]
and the two-point case gives
\[
f(\mu z+\lambda_{n}x_{n})\le\mu f(z)+\lambda_{n}f(x_{n}).
\]
The induction hypothesis bounds \(f(z)\) by
\(\sum_{i<n}\lambda_{i}'f(x_{i})\), and multiplying by \(\mu\) returns the
\(n\)-term sum.

## Worked example

Take \(f(x)=x^{2}\), \(x_{1}=1\), \(x_{2}=3\) and \(\lambda_{1}=\lambda_{2}=1/2\).
The weighted average of the inputs is \(2\), so the left side is \(f(2)=4\).
The weighted average of the outputs is \((1+9)/2=5\). Jensen predicts
\(4\le5\).

**Answer.** \(4\le5\).

**Check.** The chord through \((1,1)\) and \((3,9)\) has value \(5\) at \(x=2\),
while the parabola passes through \((2,4)\), below the chord. Convexity places
the graph below its chords, which is the inequality.

### Common mistake

The inequality reverses for a concave function. For \(f(x)=\sqrt{x}\) on
\([0,4]\), the midpoint rule gives
\(f(2)=\sqrt2\approx1.414\) against
\((\sqrt0+\sqrt4)/2=1\), so here \(f(\text{average})\ge\text{average }f\).
Decide concavity before choosing the direction.
