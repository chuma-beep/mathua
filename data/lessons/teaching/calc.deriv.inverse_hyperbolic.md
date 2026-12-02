# Inverse Hyperbolic Derivatives

**Inverse hyperbolic derivatives:** the derivatives of arsinh, arcosh and artanh, obtained by inverting the hyperbolic functions and using the identity that connects them.

## Inverting the hyperbolic functions

The inverse hyperbolic functions undo sinh, cosh and tanh. Their derivatives follow from the inverse-function rule: if the input is the hyperbolic function of the output, then the derivative of the inverse is the reciprocal of the derivative of the original, evaluated at the output expressed in terms of the input. The hyperbolic identity that the square of cosh exceeds the square of sinh by one then converts that reciprocal into a form in the input alone. The results are all algebraic, with square roots and rational expressions, even though the original functions involve exponentials.

## The three rules

The derivative of arsinh is one over the square root of one plus the square of the input, valid for every real input because the expression under the root is always positive. The derivative of arcosh is one over the square root of the square of the input minus one, valid where the input exceeds one, which is where arcosh is defined. The derivative of artanh is one over one minus the square of the input, valid inside the interval from minus one to one. Each domain matches the range of the original hyperbolic function, which is where the inverse is real.

## Recognising them in integrals

These rules are most often used backwards, as integration formulas. The integral of one over the square root of one plus the square of the input is arsinh of the input, and the integral of one over one minus the square of the input is artanh of the input. Recognising the pattern saves a trigonometric substitution and gives the answer directly in hyperbolic form. The same three expressions, with the root of a quadratic in place of a single square, are the standard first step in integrating reciprocal quadratics.

## Theorem (Derivatives of the inverse hyperbolic functions)

On their domains,
\[
(\operatorname{arsinh} x)'=\frac{1}{\sqrt{1+x^2}},\qquad
(\operatorname{arcosh} x)'=\frac{1}{\sqrt{x^2-1}}\ (x>1),\qquad
(\operatorname{artanh} x)'=\frac{1}{1-x^2}\ (|x|<1).
\]
Each formula follows from the inverse function rule applied to the corresponding hyperbolic function.

## Proof

Let \(x=\sinh y\). Then \(dx/dy=\cosh y=\sqrt{1+\sinh^2 y}=\sqrt{1+x^2}\), so by the inverse function rule
\[
\frac{dy}{dx}=\frac{1}{\sqrt{1+x^2}}.
\]
For \(x=\cosh y\) with \(y>0\), \(dx/dy=\sinh y=\sqrt{\cosh^2 y-1}=\sqrt{x^2-1}\). For \(x=\tanh y\), \(dx/dy=\operatorname{sech}^2 y=1-\tanh^2 y=1-x^2\).

## Worked example

Differentiate \(g(x)=\operatorname{arsinh}(2x)\). The outer derivative at \(u=2x\) is \(1/\sqrt{1+u^2}\), and the inner derivative is \(2\), so
\[
g'(x)=\frac{2}{\sqrt{1+4x^2}}.
\]
At \(x=0\) this equals \(2\); at \(x=1\) it equals \(2/\sqrt{5}\approx 0.8944\).

**Answer.** \(g'(x)=2/\sqrt{1+4x^2}\), with \(g'(0)=2\) and \(g'(1)=2/\sqrt{5}\).

**Check.** For large \(x\), \(g'(x)\approx 1/x\), which matches the slow logarithmic growth of \(\operatorname{arsinh}(2x)\). At \(x=0\) the tangent has slope \(2\), the same as the linearisation \(\operatorname{arsinh}(2x)\approx 2x\).

### Common mistake

\(\operatorname{arsinh} x\) is not the reciprocal of \(\sinh x\). Writing \((\operatorname{arsinh} x)'=1/\cosh x\) confuses the inverse function with the reciprocal. The inverse rule uses the derivative of the original function evaluated at the inverse point, so the answer contains \(x\) through \(\cosh(\operatorname{arsinh} x)=\sqrt{1+x^2}\). A second error is to forget the domain restriction on \(\operatorname{artanh}\).
