# The extragradient method

A plain gradient step on a saddle problem can diverge because the two blocks push the iterate around the equilibrium. The extragradient method takes a trial step first, evaluates the gradient there, and steps from the original point with the trial gradient.

## The two evaluations

The method computes a gradient at the current iterate and moves to a trial point. It then recomputes the gradient at the trial point and applies that direction to the original iterate. The trial point is never kept.

## The stability argument

For a monotone operator the extra evaluation removes the rotational overshoot that makes a single step diverge. Convergence holds for any step below the reciprocal of the Lipschitz constant, without a smaller step for the saddle case.

## The cost

Every iteration pays two gradient evaluations and one extra point in memory. In a distributed or expensive setting that doubling matters, and optimistic variants recover much of the stability with one evaluation.

To check your understanding, compute the current gradient, assume a monotone operator and pay two evaluations.

Extragradient buys stability for one extra gradient per step, and it is the reference method against which cheaper saddle solvers are measured.

## Worked example

Consider the bilinear problem \(\min_x \max_y\ xy\), whose saddle point is \((0,0)\). Run the extragradient method with step \(\eta = 0.5\) from \((1,1)\).

**Step 1.** The gradient field is \((\partial_x, -\partial_y) = (y, -x)\) as a descent direction for \(x\) and ascent for \(y\).

**Step 2.** Predict: \(\tilde z = z - \eta F(z) = (1 - 0.5 \cdot 1,\ 1 + 0.5 \cdot 1) = (0.5, 1.5)\).

**Step 3.** Correct using the gradient at the predicted point: \(z^+ = z - \eta F(\tilde z) = (1 - 0.5 \cdot 1.5,\ 1 + 0.5 \cdot 0.5) = (0.25, 1.25)\).

**Step 4.** The distance to the saddle fell from \(\sqrt{2} \approx 1.414\) to \(\sqrt{0.0625 + 1.5625} \approx 1.275\).

**Answer.** One extragradient step reduces the distance to the saddle point, whereas a plain gradient step of the same size maps \((1,1)\) to \((0.5, 1.5)\) with distance \(1.581\), an increase.

**Check.** The plain gradient iteration for this problem multiplies the vector by the matrix \(\begin{pmatrix}1 & -\eta \\ \eta & 1\end{pmatrix}\), whose spectral radius is \(\sqrt{1 + \eta^2} > 1\), so it spirals outward; the extragradient step uses a matrix with spectral radius below one.

## Derivation

For a monotone operator \(F\), the extragradient method is
\[
\tilde z^k = z^k - \eta F(z^k), \qquad z^{k+1} = z^k - \eta F(\tilde z^k).
\]
The predictor moves to where the operator is evaluated, so the correction uses a gradient that already reflects the direction the iteration is heading. The resulting iteration is contractive for \(\eta < 1/(\sqrt{2}L)\) when \(F\) is \(L\)-Lipschitz and monotone, which covers saddle-point problems with a convex-concave structure. The cost is two operator evaluations per step; the benefit is convergence where the plain method diverges.

### Common mistake

Applying a single gradient step and calling it extragradient. Without the predictor the update is exactly the divergent method above; the second evaluation is what supplies the stability.
