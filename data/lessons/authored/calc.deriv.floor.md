# Derivatives of floor and ceiling functions

The floor function is constant between integers and jumps at each integer. Its derivative is zero on every open interval between jumps.

## The floor function

On an interval between consecutive integers, the floor is constant. The derivative of a constant is zero. At an integer the function jumps and the derivative does not exist.

## Jumps

The jump occurs at every integer. The left and right values differ by one. A jump discontinuity prevents differentiability.

## Derivative on intervals

Away from integers the derivative is zero. The derivative is undefined at integers. This pattern is the simplest example of a piecewise constant function.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Derivative of the floor function)

Let \(\lfloor x\rfloor\) be the greatest integer not exceeding \(x\). On every interval \([n,n+1)\) with \(n\in\mathbb{Z}\) the function is constant, so its derivative is \(0\) at every non-integer point. At an integer \(n\) the function is not differentiable: the right difference quotient is \(0\) and the left quotient tends to \(-\infty\).

## Proof

For \(x\in(n,n+1)\) choose a neighbourhood small enough to stay inside \((n,n+1)\). There \(\lfloor\cdot\rfloor\) equals the constant \(n\), whose derivative is \(0\).

At \(x=n\), for \(0<h<1\) we have \(\lfloor n+h\rfloor=n\), so the right quotient is \(0\). For \(-1<h<0\) we have \(\lfloor n+h\rfloor=n-1\), so the left quotient is
\[
\frac{(n-1)-n}{h}=-\frac{1}{h}\to-\infty .
\]
The quotient has no finite two-sided limit, so the derivative does not exist.

## Worked example

Differentiate \(f(x)=x\lfloor x\rfloor\). On \((n,n+1)\) the product rule with the constant \(n\) gives \(f'(x)=n\). At \(x=2.5\) this is \(2\), and at \(x=-0.5\) it is \(-1\).

**Answer.** \(f'(2.5)=2\) and \(f'(-0.5)=-1\); \(f'\) is undefined at every integer.

**Check.** At \(x=1.9\) the formula gives \(1\), and directly \(f(1.9+h)=1\cdot(1.9+h)\) for small \(h\), whose slope is \(1\). At \(x=2.1\) the formula gives \(2\).

### Common mistake

Saying the floor has derivative \(0\) everywhere ignores the jumps at integers. It is also wrong to report a finite left derivative at an integer: the left quotient is \(-1/h\), which diverges. The floor is not continuous at integers, so no derivative can exist there.
