# Finite-difference gradients

A finite difference approximates a derivative from function values at nearby points. The step size trades truncation error against rounding error, and the two errors pull in opposite directions.

## The error balance

A forward difference has truncation error proportional to the step and rounding error proportional to the reciprocal of the step. The best choice is near the square root of machine precision.

## Central differences

A central difference cancels the first-order term and leaves a quadratic truncation error. It costs two evaluations and widens the usable step range, which is why it is the default for a single derivative.

## Gradients in many dimensions

A full gradient costs one evaluation per coordinate with forward differences and two with central. That cost is what motivates automatic differentiation and adjoint methods.

To check your understanding, name truncation error, cancel the first-order term and count evaluations per coordinate.

Finite differences are the fallback when no analytic derivative exists, and their accuracy is bounded by the square root of machine precision.

## Worked example

Approximate \(f'(1)\) for \(f(x) = x^2\) with \(h = 0.1\).

**Step 1.** Forward difference: \((f(1.1) - f(1))/0.1 = (1.21 - 1)/0.1 = 2.1\), an error of \(0.1\).

**Step 2.** Central difference: \((f(1.1) - f(0.9))/0.2 = (1.21 - 0.81)/0.2 = 2.0\), exact because the second-order term cancels for a quadratic.

**Step 3.** Backward difference: \((1 - 0.81)/0.1 = 1.9\). The three brackets straddle the true value \(2\).

**Step 4.** Halving \(h\) to \(0.05\) reduces the forward error to \(0.05\), so the error is first order in \(h\).

**Answer.** Forward difference error \(O(h)\), central difference error \(O(h^2)\).

**Check.** The Taylor expansion \(f(x+h) = f + hf' + \tfrac{h^2}{2}f'' + \ldots\) gives the forward error \(\tfrac{h}{2}f'' = 0.1\), and the central error \(\tfrac{h^2}{6}f^{\prime\prime\prime} = 0\) for a quadratic.

## Derivation

Expanding \(f(x \pm h)\) in Taylor series and combining the terms gives
\[
\frac{f(x+h) - f(x)}{h} = f'(x) + \frac{h}{2}f''(x) + O(h^2), \qquad
\frac{f(x+h) - f(x-h)}{2h} = f'(x) + \frac{h^2}{6}f^{\prime\prime\prime}(x) + O(h^4).
\]
The truncation error falls with \(h\), but the subtraction loses about \(\log_{10}(|f|/(h\epsilon))\) digits to cancellation, so the total error is minimised at \(h \approx \sqrt{\epsilon}\) for the forward formula and \(h \approx \epsilon^{1/3}\) for the central one. In a gradient computation the finite-difference cost also scales with the dimension.

### Common mistake

Using the smallest possible \(h\). Below the optimal scale the rounding error grows faster than the truncation error falls, and the approximate gradient becomes noise; the optimal step is a balance, not a limit.
