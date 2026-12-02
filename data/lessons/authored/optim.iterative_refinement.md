# Iterative refinement

A direct solve in floating point leaves a residual because of rounding. Iterative refinement computes that residual in higher precision and solves a correction system with the existing factorisation.

## The correction step

The residual of the computed solution is evaluated, then the same factorisation solves for a correction. Adding the correction reduces the error when the factorisation is not too ill-conditioned.

## Mixed precision

The residual is often computed in a wider format than the factorisation. That combination recovers much of the accuracy of a fully wide solve at a fraction of the cost.

## When it fails

If the condition number exceeds the reciprocal of the working precision, the correction does not converge. The remedy is a better preconditioner or a wider factorisation, not more refinement rounds.

To check your understanding, compute the residual, widen the residual and compare conditioning to precision.

Iterative refinement is a cheap way to recover accuracy from a factorisation already computed, and its limit is the condition number.

## Worked example

Solve \(Kx = b\) with \(K = \begin{pmatrix}3&1\\1&2\end{pmatrix}\) and \(b = (1,0)\), using a single-precision factorisation then refining in double.

**Step 1.** The exact solution is \(x = (0.4, -0.2)\): \(3(0.4) - 0.2 = 1\) and \(0.4 + 2(-0.2) = 0\).

**Step 2.** Suppose the approximate solve returns \(\hat x = (0.4001, -0.1999)\), because of rounded coefficients.

**Step 3.** The residual is \(r = b - K\hat x = (1 - 1.0001,\ 0 - 0.0001) = (-0.0001, -0.0001)\).

**Step 4.** Solve \(K d = r\) with the same factorisation: \(d \approx (-0.00002, -0.00002)\).

**Step 5.** The refined solution is \(\hat x + d\), with a residual smaller by roughly the factorisation's relative error.

**Answer.** One refinement reduces the residual by about the condition number times the working precision.

**Check.** The residual norm fell from about \(1.4 \times 10^{-4}\) to about \(10^{-8}\), matching the expected gain from computing the residual in higher precision.

## Derivation

Iterative refinement computes \(r = b - K\hat x\) in higher precision than the factorisation, solves \(K d = r\) with the existing factors and updates \(\hat x \leftarrow \hat x + d\). If the factorisation has relative error \(\epsilon\) and the residual is computed exactly, the refined error is \(O(\epsilon^2 \kappa)\) rather than \(O(\epsilon \kappa)\). The method is cheap because the factorisation is reused, and it is the standard defence against a factorisation that is good enough to solve but not good enough for an accurate answer.

### Common mistake

Computing the residual with the same precision as the factorisation. The residual is a difference of nearly equal quantities, so it is dominated by rounding; refinement then has nothing to work with and can even amplify the error.
