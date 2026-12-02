# Trigonometric limits

This lesson develops trigonometric limits through three connected ideas. Work through the sections in order and check each example before moving on.

## The fundamental sine limit

The limit of sine of x divided by x as x approaches zero is one. The angle must be measured in radians for this limit to hold.

The result follows from comparing the areas of a triangle, a sector and a larger triangle. It is the foundation for the derivatives of the trigonometric functions.

A common error is to use degrees. In degrees the limit is pi divided by one hundred eighty, so always convert before applying the rule.

## Scaling the argument

If the argument is k times x, the limit of sine of k x divided by x is k. The factor appears because the argument and the denominator must be matched.

For a ratio of two scaled sines, the limit is the ratio of the two scale factors. The constants must be nonzero for the division to make sense.

Multiply and divide by the missing factor rather than guessing. The algebraic step makes the cancellation visible.

## Related trigonometric limits

The limit of one minus cosine of x divided by x squared is one half. The limit of tangent of x divided by x is one.

These follow from the fundamental sine limit and the Pythagorean identity. They are used when differentiating sine, cosine and tangent from the definition.

Combine the limits with the limit laws. A product or quotient of trigonometric expressions can often be reduced to known pieces.

## Theorem (The fundamental trigonometric limits)

With arguments in radians,
\[
\lim_{x \to 0} \frac{\sin x}{x} = 1, \qquad \lim_{x \to 0} \frac{1 - \cos x}{x} = 0, \qquad \lim_{x \to 0} \frac{\tan x}{x} = 1 .
\]
The first limit is the foundation; the other two follow from it by algebraic identities.

## Proof

For \(0 < x < \pi/2\), compare three areas: the triangle with vertices \((0,0)\), \((1,0)\), \((\cos x, \sin x)\); the sector of the unit circle of angle \(x\); and the triangle with vertices \((0,0)\), \((1,0)\), \((1, \tan x)\). Their areas are \(\tfrac12 \sin x\), \(\tfrac12 x\) and \(\tfrac12 \tan x\), so
\[
\sin x \le x \le \tan x .
\]
Divide by \(\sin x > 0\) to get \(1 \le x/\sin x \le 1/\cos x\). As \(x \to 0^{+}\), \(\cos x \to 1\), so the squeeze forces \(x/\sin x \to 1\). The function \(\sin x / x\) is even, so the left limit is the same. For the second limit,
\[
\frac{1 - \cos x}{x} = \frac{2 \sin^{2}(x/2)}{x} = \sin(x/2) \cdot \frac{\sin(x/2)}{x/2},
\]
and both factors tend to \(0\) and \(1\). For the third, \(\tan x / x = (\sin x / x)(1/\cos x) \to 1\).

## Worked example

Evaluate
\[
\lim_{x \to 0} \frac{\sin 5x}{3x} .
\]
Write the quotient as
\[
\frac{\sin 5x}{3x} = \frac{5}{3} \cdot \frac{\sin 5x}{5x}.
\]
As \(x \to 0\), also \(5x \to 0\), so the second factor tends to \(1\). The limit is \(5/3\).

**Answer.** \(5/3\).

**Check.** At \(x = 0.001\) the quotient is \(\sin(0.005)/0.003 = 1.66666\ldots\), consistent with \(5/3 = 1.6666\ldots\).

### Common mistake

The limit \(\sin x / x \to 1\) holds only in radians. In degrees the same quotient tends to \(\pi/180\), because a degree is a different unit. The limit also applies to a ratio, not to a difference: \(\sin x - x\) is of order \(x^{3}\), and replacing \(\sin x\) by \(x\) inside that difference gives the wrong answer.
