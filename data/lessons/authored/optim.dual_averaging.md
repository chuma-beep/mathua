# Dual averaging

Dual averaging accumulates gradients in a dual space and returns a primal point from the running sum. It is the lazy counterpart of mirror descent, which applies each gradient immediately.

## The running average

The method adds each gradient to a dual accumulator and then maps the accumulator back through the divergence. The primal iterate is therefore a function of the whole history rather than of the last step.

## Lazy versus greedy

Mirror descent is greedy: it moves as soon as a gradient arrives. Dual averaging is lazy: it stays near the current average and moves only when the accumulated evidence shifts, which gives smoother iterates and simpler regularisation.

## The regulariser view

The accumulator can be read as a penalty that pulls the iterate toward the origin of the dual space. Changing the penalty changes the method, and the proximal form of the penalty recovers several known algorithms.

To check your understanding, accumulate gradients in the dual, contrast with mirror descent and read the accumulator as a penalty.

Dual averaging trades immediate responsiveness for a stable average, which is why it suits problems where the gradient is noisy and the regulariser is part of the objective.

## Worked example

Minimise a one-dimensional function whose subgradients alternate: \(g_1 = 1\), \(g_2 = -1\), with step sequence \(\eta_k = 1\) for both steps, starting from the origin, by dual averaging.

**Step 1.** Dual averaging keeps a running sum of gradients: \(\bar g_k = \sum_{i \le k} g_i\).

**Step 2.** After one step, \(\bar g_1 = 1\), and the iterate is \(x_1 = \arg\min_x\ \bar g_1 x + \tfrac{1}{2\eta}\|x\|^2 = -\eta \bar g_1 = -1\).

**Step 3.** After two steps, \(\bar g_2 = 0\), so \(x_2 = 0\).

**Answer.** The averaged iterate returns to the origin, which is the minimiser of \(f(x) = |x|\) here.

**Check.** The iterates are \(x_k = -\eta_k \bar g_k\), the negative of the scaled average gradient, so alternating gradients cancel exactly.

## Derivation

Dual averaging maintains \(x_k = \arg\min_x\ \left(\bar g_k^\top x + \frac{\psi(x)}{\eta_k}\right)\) with a strongly convex \(\psi\), which for the quadratic gives \(x_k = -\eta_k \bar g_k\). The analysis bounds the regret by the dual norm of the averaged gradient:
\[
\sum_{k} g_k^\top(x_k - x^\star) \le \frac{\psi(x^\star)}{\eta_K} + \frac{1}{2}\sum_k \eta_k \|g_k\|^2 ,
\]
and choosing \(\eta_k \propto 1/\sqrt{k}\) gives \(O(\sqrt{K})\) regret. Because only the average of the gradients enters, the method is insensitive to the order of the gradients and does not require a decreasing step for the iterate to settle.

### Common mistake

Keeping the last gradient instead of the running sum. Without averaging the method degenerates to a subgradient step with a fixed direction, and alternating gradients produce persistent oscillation.
