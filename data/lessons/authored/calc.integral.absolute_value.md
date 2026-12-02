# Integrals of absolute values

An absolute value removes a sign, so integrate it by splitting at the point where the expression inside is zero.

## Where the sign changes

The expression inside the absolute value changes sign at its zero. Split the integral there.

On the negative side, \(|x|=-x\). On the positive side, \(|x|=x\).

The split point is not optional, because the formula changes there.

## Symmetry

For an even integrand, the integral over \([-a,a]\) is twice the integral over \([0,a]\) or \([-a,0]\) if the function is even.

\(|x|\) is even, so \(\int_{-a}^{a}|x|dx=a^2\).

Symmetry can save work, but only when the integrand is genuinely even.

## Checking the area

The integral of \(|x|\) is an area, so it cannot be negative. A negative answer signals a sign error in the piece.

Sketching the V-shape makes the two triangles visible and checks the arithmetic.

The same splitting idea handles \(|x-c|\) after a shift.

A shifted absolute value \(|x-c|\) splits at \(c\). Shifting does not change the area of the corresponding triangles.

## Theorem (Integrating an absolute value)

For integrable functions \(f\) on \([a,b]\), \(\left|\int_a^b f\right| \le \int_a^b |f|\). To compute \(\int_a^b |f|\) exactly, split the interval at every zero of \(f\) and replace \(|f|\) by \(f\) or \(-f\) on each piece.

## Proof

The inequality follows from \(-|f| \le f \le |f|\) and monotonicity of the integral. The splitting rule follows because on a piece where \(f\) keeps one sign, \(|f|\) is either \(f\) or \(-f\), and the integral is additive over adjacent intervals.

## Worked example

Compute \(\int_{-2}^{3} |x-1|\,dx\). The zero is at \(x=1\). On \([-2,1]\), \(|x-1| = 1-x\), so the integral is
\[
\left[x - \frac{x^2}{2}\right]_{-2}^{1} = \frac12 - (-4) = \frac92.
\]
On \([1,3]\), \(|x-1| = x-1\), so the integral is
\[
\left[\frac{x^2}{2}-x\right]_{1}^{3} = \frac32 - \left(-\frac12\right) = 2.
\]
The total is \(9/2 + 2 = 13/2\).

**Answer.** \(13/2\).

**Check.** The two triangles have heights \(3\) and \(2\) and bases \(3\) and \(2\), so their areas are \(9/2\) and \(2\).

### Common mistake

Writing \(\int |f| = |\int f|\) is false whenever \(f\) changes sign: here \(\int_{-2}^{3}(x-1)\,dx = 5/2\), while \(\int |x-1| = 13/2\). The absolute value belongs inside the integral.
