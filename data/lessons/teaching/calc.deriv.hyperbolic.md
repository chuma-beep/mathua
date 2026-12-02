# Derivatives of Hyperbolic Functions

**Hyperbolic functions:** $\sinh x = (e^x - e^{-x})/2$ and $\cosh x = (e^x + e^{-x})/2$, with $\tanh x = \sinh x/\cosh x$. Their derivatives follow from the exponentials and come in pairs without the sign changes of the circular functions.

## Defined from exponentials

Differentiating the definitions gives $(\sinh x)' = \cosh x$ and $(\cosh x)' = \sinh x$. The minus sign in $\sinh$ and the plus sign in $\cosh$ cancel the sign produced by differentiating $e^{-x}$, which is why the pair closes on itself. The identity $\cosh^2 x - \sinh^2 x = 1$ plays the role that $\sin^2 + \cos^2 = 1$ plays for the circular functions.

## Worked: the three basic derivatives

1. $(\sinh x)' = \cosh x$.
2. $(\cosh x)' = \sinh x$.
3. $(\tanh x)' = 1/\cosh^2 x$, since the quotient rule and the identity above leave $\cosh^2 - \sinh^2$ over $\cosh^2$.

## Chain rule with hyperbolic functions

The chain rule applies exactly as it does to the circular functions. For $f(x) = \sinh(3x)$, the derivative is $3\cosh(3x)$; for $f(x) = \cosh(x^2)$, it is $2x\sinh(x^2)$. For $\tanh(x/2)$, the outer derivative is $1/\cosh^2(x/2)$ and the inner derivative is $1/2$, so the result is $(1/2)/\cosh^2(x/2)$.

## Theorem (Derivatives of the hyperbolic functions)

For all real \(x\),
\[
(\sinh x)' = \cosh x, \qquad (\cosh x)' = \sinh x, \qquad (\tanh x)' = \operatorname{sech}^2 x .
\]
Each identity follows from the exponential definitions and holds on the whole line.

## Proof

Write \(\sinh x = (e^{x} - e^{-x})/2\) and differentiate term by term:
\[
(\sinh x)' = \frac{e^{x} + e^{-x}}{2} = \cosh x .
\]
The same computation with \(\cosh x = (e^{x} + e^{-x})/2\) gives
\[
(\cosh x)' = \frac{e^{x} - e^{-x}}{2} = \sinh x .
\]
For the tangent, use the quotient rule on \(\tanh x = \sinh x/\cosh x\):
\[
(\tanh x)' = \frac{\cosh x \cdot \cosh x - \sinh x \cdot \sinh x}{\cosh^2 x}
= \frac{\cosh^2 x - \sinh^2 x}{\cosh^2 x} = \frac{1}{\cosh^2 x},
\]
because \(\cosh^2 x - \sinh^2 x = 1\). That last expression is \(\operatorname{sech}^2 x\).

### Common mistake

The hyperbolic functions do not carry the minus sign of their trigonometric cousins: \((\cosh x)' = +\sinh x\), whereas \((\cos x)' = -\sin x\). A second error is to differentiate \(\tanh x\) as if it were \(\tan x\), which gives \(\operatorname{sech}^2 x\) only by accident of a different identity; the correct route is the quotient rule above, and \(\tanh\) has no singularities on the real line.
