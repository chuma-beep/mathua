# Differentiable layers

A differentiable layer is a building block whose output is defined by an optimisation or a fixed point rather than by an explicit formula. The layer is trained end to end because its derivative is available.

## Construction

The layer states an inner problem whose data depend on the input. The forward pass solves it, and the backward pass differentiates the solution through the optimality conditions.

## The examples

Sparse coding, projection onto a convex set and equilibrium models are all differentiable layers. A projection layer is a quadratic program whose derivative is a linear system on the active set.

## The design constraint

The inner problem must be strictly convex or otherwise have a unique solution, because a nonunique solution has no well-defined derivative. Regularisation is what makes the layer well posed.

To check your understanding, define an inner problem, name sparse coding and require uniqueness.

A differentiable layer is an optimisation embedded in a network, and uniqueness of its inner solution is the condition that makes it trainable.

## Worked example

A layer outputs \(z\) solving \(z = \tanh(0.5z + x)\). Find \(dz/dx\) at \(x = 0\).

**Step 1.** At \(x = 0\) the equation is \(z = \tanh(0.5z)\), whose solution is \(z = 0\).

**Step 2.** Differentiate both sides: \(dz/dx = \operatorname{sech}^2(0.5z + x)\,(0.5\,dz/dx + 1)\).

**Step 3.** At \(z = 0, x = 0\), \(\operatorname{sech}^2(0) = 1\), so \(dz/dx = 0.5\,dz/dx + 1\).

**Step 4.** Solve: \(0.5\,dz/dx = 1\), so \(dz/dx = 2\).

**Answer.** \(\dfrac{dz}{dx} = 2\) at the origin.

**Check.** A small perturbation to \(x = 0.01\) gives \(z\) near \(0.02\) from the linearisation; solving the equation numerically gives \(z \approx 0.0199\), consistent with the slope.

## Derivation

An implicit layer defines its output by an equation \(g(z,x,\theta) = 0\) rather than by an explicit sequence of operations. The forward pass solves that equation, for example by fixed-point iteration or a Newton method, and the backward pass applies the implicit function theorem:
\[
\frac{dz}{dx} = -\left(\frac{\partial g}{\partial z}\right)^{-1}\frac{\partial g}{\partial x}.
\]
The inner solve is reused, so the backward pass costs one linear solve rather than a replay of every forward iteration. Memory is constant in the number of iterations, and the gradient is exact for the converged output, which is the property that makes implicit layers attractive for deep equilibrium models and for optimisation layers.

### Common mistake

Storing every fixed-point iteration and backpropagating through them. That is correct for the truncated computation but not for the fixed point, and it costs memory proportional to the iteration count, which is the cost the implicit formulation exists to avoid.
