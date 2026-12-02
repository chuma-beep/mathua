# AdaGrad optimization

## Accumulating squared gradients

AdaGrad adapts the learning rate to each parameter. It accumulates the squares of past gradients and divides the current gradient by the square root of that accumulator. At step t, add the square of the current gradient to the accumulator: G_t = G_{t-1} + g_t^2. A first gradient of 3 gives G_1 = 9. A second gradient of 4 gives G_2 = 9 + 16 = 25.

## The first update

The first update is w_1 = w_0 - eta g_1 / sqrt(G_1). With g_1 = 3, G_1 = 9 and eta = 10, the denominator is 3 and the update is 10. Starting at w_0 = 20 gives w_1 = 10. The sign of the gradient controls the direction. A positive gradient decreases the parameter.

## Later updates and diminishing steps

At the second step, use G_2 in the denominator. With g_2 = 4 and G_2 = 25, the second update is 10 x 4 / 5 = 8. The second step is smaller than the first because the accumulator grew. This diminishing step is the defining behaviour of AdaGrad. Parameters with large past gradients receive smaller steps.

## Theorem (Adagrad scales each coordinate by its accumulated gradient)

Adagrad keeps $G_k=\sum_{j\le k}g_j^2$ elementwise and updates $w\leftarrow w-\eta g/\sqrt{G_k+\varepsilon}$, so a coordinate with a consistently large gradient gets a proportionally smaller step and the effective rate decays like $1/\sqrt k$.

## Proof

Dividing by $\sqrt{G_k}$ normalises each coordinate by the root-mean-square of its own history, which equalises the progress across directions with very different scales. Since $G_k$ grows linearly for a stationary gradient, the step shrinks like $1/\sqrt k$, giving the decaying-rate behaviour that the convergence theory requires.

## Worked example

**Step 1.** Constant gradient 1 in both coordinates, $\eta=0.1$, $\varepsilon=0$.
**Step 2.** Steps: $0.1/1=0.1$, then $0.1/\sqrt2=0.0707$, then $0.1/\sqrt3=0.0577$.
**Step 3.** Sum of steps after 100 iterations is about $0.1\cdot2\sqrt{100}=2$.

**Answer.** step decay $1/\sqrt k$, total displacement $2$ after 100 steps.

**Check.** A plain gradient descent with the same $\eta$ would move $10$ units, so the accumulated normalisation has slowed the run by a factor of five.

### Common mistake

using Adagrad for a long training run; the monotone decay of the step eventually stalls learning, which RMSprop and Adam fix.
