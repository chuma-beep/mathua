# Implicit differentiation of layers

Many layers compute their output by solving an equation rather than by a fixed formula. Implicit differentiation differentiates through that solution without unrolling the solver.

## The implicit function theorem

If the output satisfies an equation with a nonsingular derivative in the output, the derivative of the output with respect to the parameters exists and solves a linear system. That system is built from the same Jacobian the solver already factorises.

## The adjoint solve

The gradient of a loss with respect to the parameters needs one linear solve with the transposed Jacobian. The cost equals one solver step regardless of how many iterations the forward solve took.

## The fixed-point case

When the layer outputs a fixed point, the derivative is obtained from the fixed-point equation directly. This is what makes implicit layers cheap and what makes their memory independent of depth.

To check your understanding, state the defining equation, use the transposed Jacobian and differentiate the fixed-point equation.

Implicit differentiation removes the memory cost of unrolling and replaces it with one linear solve, which is the same system the forward pass already handles.

## Worked example

A layer computes the fixed point \(z = f(z,\theta) = 0.5 z + \theta\). Find \(dz/d\theta\) at \(\theta = 2\).

**Step 1.** Solve the fixed point: \(z = 0.5z + 2\), so \(z = 4\).

**Step 2.** Differentiate implicitly: \(dz/d\theta = 0.5\,dz/d\theta + 1\).

**Step 3.** Solve: \(dz/d\theta (1 - 0.5) = 1\), so \(dz/d\theta = 2\).

**Answer.** A unit increase in \(\theta\) raises the fixed point by \(2\).

**Check.** Finitely perturbing \(\theta\) to \(2.1\) gives \(z = 4.2\), a change of \(0.2\) for a change of \(0.1\) in \(\theta\), matching the derivative.

## Derivation

Let \(z^\star(\theta)\) satisfy \(g(z,\theta) = z - f(z,\theta) = 0\). Differentiating with respect to \(\theta\),
\[
\frac{\partial g}{\partial z}\frac{dz}{d\theta} + \frac{\partial g}{\partial\theta} = 0,
\]
so
\[
\frac{dz}{d\theta} = \left(I - \frac{\partial f}{\partial z}\right)^{-1}\frac{\partial f}{\partial \theta}.
\]
The inverse exists when the fixed-point iteration is a contraction, since the spectral radius of \(\partial f/\partial z\) is then below one. The backward pass solves a linear system with this matrix rather than unrolling the iteration, so memory stays constant in the number of iterations and the gradient is exact for the converged fixed point.

### Common mistake

Backpropagating through a truncated iteration and treating the last iterate as the fixed point. That computes the gradient of the truncated map, which differs from the true implicit gradient by a term that decays only as fast as the iteration converges.
