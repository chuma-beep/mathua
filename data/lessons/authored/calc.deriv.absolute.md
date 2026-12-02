# Derivatives of absolute value functions

The absolute value function has a corner at zero. Its one-sided derivatives are minus one and one, so the derivative does not exist there.

## One-sided derivatives

For x greater than a, the absolute value is x minus a and the derivative is one. For x less than a, it is a minus x and the derivative is minus one. The two sides disagree at a.

## The corner

The graph changes direction at the vertex. A corner is not differentiable. The function is still continuous there.

## Differentiability

A function is differentiable at a point only when both one-sided derivatives exist and agree. The absolute value fails that test at its vertex. Away from the vertex it is differentiable.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Derivative of the absolute value)

Let \(f(x)=|x|\). For \(x\neq 0\),
\[
f'(x)=\frac{x}{|x|}=\operatorname{sgn}(x),
\]
and \(f'(0)\) does not exist. More generally, if \(g\) is differentiable at \(a\) and \(g(a)\neq 0\), then \(|g|\) is differentiable at \(a\) with derivative \(\operatorname{sgn}(g(a))\,g'(a)\).

## Proof

For \(x>0\) the function agrees with the identity on a neighbourhood of \(x\), so the derivative is \(1=x/|x|\). For \(x<0\) it agrees with \(-x\), so the derivative is \(-1=x/|x|\).

At \(0\) the one-sided difference quotients are
\[
\frac{|0+h|-|0|}{h}=\frac{|h|}{h}=1\ (h>0),\qquad -1\ (h<0).
\]
The two one-sided limits differ, so the two-sided limit does not exist and \(f\) is not differentiable at \(0\). For the composite case, apply the chain rule on each side of the set where \(g=0\) and note that differentiability of \(g\) with \(g(a)\neq 0\) keeps \(g\) of one sign near \(a\).

## Worked example

Differentiate \(F(x)=|x^2-1|\). The inner factor \(x^2-1\) is negative exactly on \((-1,1)\), so
\[
F(x)=
\begin{cases}
x^2-1, & |x|\ge 1,\\
1-x^2, & |x|<1.
\end{cases}
\]
On the open pieces the chain rule gives \(F'(x)=2x\) for \(|x|>1\) and \(F'(x)=-2x\) for \(|x|<1\). At \(x=1\) the right quotient tends to \(2\) and the left quotient to \(-2\). At \(x=-1\) the right quotient tends to \(-2\) and the left quotient to \(2\).

**Answer.** \(F'(x)=2x\) for \(|x|>1\), \(F'(x)=-2x\) for \(|x|<1\), and \(F'\) is undefined at \(x=\pm 1\).

**Check.** At \(x=2\), \(F'(2)=4\) matches the direct derivative of \(x^2-1\). At \(x=0\), \(F'(0)=-0=0\), and indeed \(1-x^2\) has a maximum there.

### Common mistake

Writing \(\frac{d}{dx}|x|=1\) is wrong for negative \(x\): the graph falls with slope \(-1\). A second error is to assume \(|g|\) inherits every derivative of \(g\); the corner at a zero of \(g\) survives unless \(g'\) also vanishes there, and even then the second derivative usually fails.
