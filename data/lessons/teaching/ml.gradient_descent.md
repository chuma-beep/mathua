# Gradient Descent

**Gradient descent:** For parameters $w$ and loss $L$, repeat $w \leftarrow w - \eta \nabla L(w)$: step opposite the gradient, scaled by the learning rate $\eta$. The negative gradient is the locally steepest downhill direction.

## Worked: one gradient step

Take weight $w = 1$, gradient $\nabla L = 2$, learning rate 0.1:
1. Scale the gradient: $0.1 \cdot 2 = 0.2$.
2. Step against it: $w \leftarrow 1 - 0.2 = 0.8$.
3. The loss falls: on $L = w^2$ it drops from 1 to 0.64.

So each step trades gradient information for loss decrease, small, repeated, downhill.

## Worked: stochastic versus batch cost

Take 1000 training points and mini-batches of 32:
1. Batch gradient descent computes all 1000 gradients, then takes 1 step per epoch.
2. Mini-batch SGD takes $1000/32 \approx 31$ steps per epoch on noisy estimates.
3. SGD with one sample per update takes 1000 noisy steps per epoch, fastest per step, noisiest direction.

So batch size trades gradient accuracy against update count: more noise per step, many more steps per pass.

## When descent diverges

The same rule with $\eta$ too large overshoots: on $L = w^2$ from $w = 1$ with $\eta = 1.5$, the update jumps to $1 - 1.5\cdot 2 = -2$, and the loss grows from 1 to 4. Too large diverges, too small crawls, the rate must be tuned between the two.

## Theorem (gradient descent converges for a smooth convex objective)

For $f$ with $L$-Lipschitz gradient, the iteration $x_{k+1}=x_k-\eta\nabla f(x_k)$ with $\eta<2/L$ converges; with $\eta=1/L$ the objective decreases by at least $\|\nabla f\|^2/(2L)$ per step, and for $\mu$-strongly convex $f$ the distance contracts by $1-\mu/L$.

## Proof

Descent lemma: $f(x-\eta g)\le f(x)-\eta\|g\|^2+\frac{L\eta^2}{2}\|g\|^2=f(x)-\eta(1-\frac{L\eta}{2})\|g\|^2$. For $\eta<2/L$ the coefficient is positive, so each step decreases $f$ unless the gradient vanishes. Strong convexity adds $f(x)-f^*\le\|g\|^2/(2\mu)$, which converts the decrease into a linear contraction of the suboptimality.

## Worked example

**Step 1.** $f(x)=\frac12x^{\mathsf T}Ax$ with $A=\mathrm{diag}(1,10)$, start $(1,1)$, $\eta=0.1$.
**Step 2.** Gradient $(1,10)$, step gives $(0.9,\,0)$.
**Step 3.** Next gradient $(0.9,0)$, step gives $(0.81,\,0)$, converging at rate $0.9$ in the first coordinate and $0$ in the second.

**Answer.** converges in the stiff coordinate immediately, at rate $0.9$ in the flat one.

**Check.** The condition number is 10, so the contraction factor is $1-\mu/L=0.9$, exactly as observed.

### Common mistake

using a step size above $2/L$; the iterates then oscillate with growing amplitude even for a convex quadratic.
