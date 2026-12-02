# Derivatives of sign functions

The sign function is minus one for negative inputs, zero at zero and one for positive inputs. It is constant on each side of zero.

## The sign function

The derivative is zero for every nonzero input. At zero the function jumps from minus one to one. The derivative does not exist at the jump.

## The jump

The jump size is two. The function is not continuous at zero, so it cannot be differentiable there. The derivative exists on both open sides.

## Products with sign

A product involving the sign function may have a product-rule derivative away from zero. The sign is constant there. At zero the product may still be differentiable if the other factor vanishes.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Derivatives involving the sign function)

Let \(\operatorname{sgn}(x)=1\) for \(x>0\), \(-1\) for \(x<0\) and \(0\) at \(0\). Then \(\operatorname{sgn}'(x)=0\) for \(x\neq0\), and the derivative does not exist at \(0\). Moreover
\[
|x|=x\operatorname{sgn}(x),\qquad \frac{d}{dx}|x|=\operatorname{sgn}(x)\ (x\neq0),
\]
and for \(f(x)=x|x|\),
\[
f'(x)=2|x|\quad(x\neq0),\qquad f'(0)=0 .
\]

## Proof

On \((0,\infty)\) the sign function equals the constant \(1\), and on \((-\infty,0)\) it equals \(-1\), so its derivative is \(0\) on both open pieces. At \(0\) it jumps from \(-1\) to \(1\), so it is not continuous and cannot be differentiable.

For \(x>0\), \(x\operatorname{sgn}(x)=x\), whose derivative is \(1=\operatorname{sgn}(x)\). For \(x<0\), \(x\operatorname{sgn}(x)=-x\), whose derivative is \(-1=\operatorname{sgn}(x)\).

Finally \(x|x|=x^2\) for \(x\ge0\) and \(-x^2\) for \(x<0\). On each open side the derivative is \(2x\), which equals \(2|x|\), and at \(0\) the difference quotient is \(|h|\to0\), so \(f'(0)=0\).

## Worked example

Differentiate \(g(x)=(x-1)\operatorname{sgn}(x-1)\) away from \(x=1\). On each side the sign is constant:
\[
g'(x)=\operatorname{sgn}(x-1)\quad(x\neq1).
\]
At \(x=0\), \(g'(0)=-1\); at \(x=3\), \(g'(3)=1\). At \(x=1\) the function has a corner and no derivative.

**Answer.** \(g'(x)=\operatorname{sgn}(x-1)\) for \(x\neq1\), and \(g'\) is undefined at \(x=1\).

**Check.** For \(x>1\), \(g(x)=x-1\), whose slope is \(1\); for \(x<1\), \(g(x)=1-x\), whose slope is \(-1\). The two slopes meet at a corner at \(x=1\).

### Common mistake

The sign function is not differentiable at \(0\), even though it is defined there and takes the value \(0\). A second error is to write \((x\operatorname{sgn}x)'=1\cdot\operatorname{sgn}x+x\cdot0\) and then claim the formula holds at \(0\); the product rule needs both factors differentiable at the point, and \(\operatorname{sgn}\) is not.
