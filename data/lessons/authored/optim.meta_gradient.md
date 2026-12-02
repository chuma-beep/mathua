# Meta-gradients

A meta-gradient is the derivative of a training outcome with respect to a parameter of the training procedure. It answers how the final model would change if an initialisation or a step size changed.

## The two levels

The inner level runs a training algorithm for a fixed number of steps. The outer level measures the resulting model on a validation set and asks for the derivative with respect to the procedure's parameters.

## The backward pass

The outer derivative is computed by differentiating through the inner steps, either by unrolling or by the implicit function theorem at the inner solution. Unrolling is exact for a truncated run and costly in memory.

## The use

Meta-gradients tune learning rates, initialisations and loss weights, and they underlie few-shot adaptation. Their practical limit is variance, because a derivative through many stochastic steps is noisy.

To check your understanding, run inner training, unroll or use implicit form and tune learning rates.

A meta-gradient is a gradient through a learning process, and its cost is the memory or the approximation used to cross the inner loop.

## Worked example

One-dimensional MAML with task loss \(L_{\text{train}}(\theta) = \tfrac12(\theta-1)^2\), validation loss \(L_{\text{val}}(\theta) = \tfrac12(\theta-2)^2\), inner step \(\alpha = 0.1\), start \(\theta = 0\).

**Step 1.** Inner update: \(\theta' = \theta - \alpha L'_{\text{train}}(\theta) = 0 - 0.1(0 - 1) = 0.1\).

**Step 2.** The meta-gradient is \(\dfrac{\partial L_{\text{val}}(\theta')}{\partial \theta} = (1 - \alpha L''_{\text{train}}(\theta)) L'_{\text{val}}(\theta')\).

**Step 3.** Here \(L''_{\text{train}} = 1\), so the factor is \(0.9\), and \(L'_{\text{val}}(0.1) = 0.1 - 2 = -1.9\).

**Step 4.** The meta-gradient is \(0.9 \times (-1.9) = -1.71\), compared with \(-1.9\) if the inner step were ignored.

**Answer.** The meta-gradient includes the factor \(0.9\), which accounts for how the inner step itself changes with \(\theta\).

**Check.** A finite difference with \(\theta = 0.01\) gives \(\theta' = 0.109\), validation loss \(0.5(1.891)^2 = 1.788\); at \(\theta = 0\) the loss is \(0.5(1.9)^2 = 1.805\), a change of \(-0.017\) over \(0.01\), matching \(-1.71\) to two digits.

## Derivation

MAML differentiates through the inner optimisation step. With \(\theta' = \theta - \alpha \nabla L_{\text{train}}(\theta)\),
\[
\nabla_\theta L_{\text{val}}(\theta') = \left(I - \alpha \nabla^2 L_{\text{train}}(\theta)\right)\nabla L_{\text{val}}(\theta').
\]
The Hessian-vector product is the expensive term. First-order MAML drops it, using \(I\) in its place, which is accurate when the inner step is small or the loss is nearly quadratic with a small curvature. The full version needs a second backward pass through the inner gradient.

### Common mistake

Applying the inner update in place and then differentiating the validation loss as if \(\theta\) were unchanged. That drops the whole curvature factor and gives a meta-gradient that is biased toward tasks whose inner solution is insensitive to the initialisation.
