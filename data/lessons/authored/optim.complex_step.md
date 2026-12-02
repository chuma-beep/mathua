# Complex-step differentiation

The complex step evaluates a real function at a complex argument and reads the derivative from the imaginary part. It has no subtractive cancellation, so the step can be extremely small.

## The formula

For an analytic function, the imaginary part of the value at a point shifted by an imaginary step divided by the step equals the derivative to second order. No difference of two nearly equal real numbers appears.

## The step size

The step can be as small as a fraction of machine precision, because cancellation is absent. The accuracy is then limited by the second-order truncation term rather than by rounding.

## The requirement

The function must be analytic and the code must accept complex arguments. Branch cuts, absolute values and comparisons break analyticity, so the technique applies to a restricted but useful class.

To check your understanding, shift by an imaginary step, avoid cancellation and require analyticity.

Complex-step differentiation buys near machine-precision derivatives at the price of a complex-aware implementation.

## Worked example

Approximate \(f'(1)\) for \(f(x) = x^2\) by the complex step \(h = 10^{-20}\).

**Step 1.** Evaluate \(f(1 + ih) = (1 + ih)^2 = 1 + 2ih - h^2\).

**Step 2.** Take the imaginary part and divide by \(h\): \(\operatorname{Im} f(1+ih)/h = 2h/h = 2\).

**Step 3.** The real part carries the \(-h^2\) term, which is \(10^{-40}\) and vanishes in double precision.

**Step 4.** The result is exact to working precision, whereas a real step of \(10^{-20}\) would give complete cancellation.

**Answer.** \(f'(1) = 2\) exactly, with no step-size tuning.

**Check.** For \(f(x) = \sin x\) at \(x = 0\), \(\operatorname{Im}\sin(ih)/h = \sinh(h)/h \approx 1 + h^2/6\), which is \(1\) to machine precision for \(h = 10^{-20}\).

## Derivation

For a real analytic \(f\), the expansion \(f(x + ih) = f(x) + ih f'(x) - \tfrac{h^2}{2}f''(x) - \cdots\) separates the derivative into the imaginary part with no subtraction of nearly equal quantities. The derivative is therefore \( \operatorname{Im} f(x+ih)/h \) with truncation error \(O(h^2)\) and no cancellation error, so \(h\) can be as small as \(10^{-20}\) and the accuracy is limited only by the function evaluation. The requirement is that \(f\) be implemented for complex arguments and be analytic in a neighbourhood of the real axis; branching, absolute values and comparisons break it.

### Common mistake

Applying the trick to a function with a branch cut or a non-analytic operation on the path. A complex step through an absolute value or a maximum returns the derivative of a different branch, and the answer is wrong rather than merely imprecise.
