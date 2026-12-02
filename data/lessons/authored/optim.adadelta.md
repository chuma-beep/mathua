# Adadelta

Adadelta adapts the step size per coordinate and removes the global learning rate entirely. It keeps two running averages, one of squared gradients and one of squared updates, and divides one root mean square by the other to form the step. The scale of the objective therefore cancels, and a coordinate whose gradients have been large takes smaller steps than one whose gradients have been small.

## Running averages

Write \(g_t = \nabla f(x_{t-1})\) for the gradient at the current point, let \(\rho \in (0,1)\) be the decay rate, usually \(0.9\) or \(0.95\), and let \(\varepsilon > 0\) be a small constant, usually \(10^{-6}\). The two accumulators are

\[
E[g^2]_t = \rho\, E[g^2]_{t-1} + (1-\rho)\, g_t^2,
\qquad
E[\Delta x^2]_t = \rho\, E[\Delta x^2]_{t-1} + (1-\rho)\, \Delta x_t^2,
\]

both initialised at zero, with \(\Delta x_t\) the step taken at iteration \(t\). The first is the exponential moving average of the squared gradient: it tracks how large the gradient has been, with older values fading by a factor \(\rho\) per step. The second is the same average for the squared step: it tracks how large the recent steps have been. Both are computed coordinate by coordinate.

Two properties of the averages matter for what follows. They are positive, so their square roots are real. They are measured in different units: \(E[g^2]\) is in units of \(f^2/x^2\) and \(E[\Delta x^2]\) in units of \(x^2\), so the square roots are in units of \(f/x\) and \(x\) respectively.

## The step

The update is

\[
\Delta x_t = -\,\frac{\sqrt{E[\Delta x^2]_{t-1} + \varepsilon}}{\sqrt{E[g^2]_t + \varepsilon}}\, g_t,
\qquad
x_t = x_{t-1} + \Delta x_t.
\]

The multiplicative factor is the quotient of two root mean squares, and the gradient supplies the direction. That is the whole step: there is no separate learning rate. The numerator uses the average of the previous steps, not the current one, because the current step is what is being computed. The stability constant \(\varepsilon\) keeps the quotient finite when both averages are near zero, which happens at the start.

Taking the quotient of the two root mean squares is a units argument. The numerator is an update size in units of \(x\); the denominator is a gradient size in units of \(f/x\); the quotient has units of \(x^2/f\), exactly the units of a learning rate that turns a gradient into a step. The quotient is therefore a step size that adapts without being told the scale of either \(x\) or \(f\).

Worked three steps on \(f(x) = x^2\), starting with \(\rho = 0.5\), \(\varepsilon = 0\), and the accumulators already warmed to \(E[g^2]_{t-1} = 4\) and \(E[\Delta x^2]_{t-1} = 1\).

1. At the current point \(g_t = 3\). The quotient is \(\sqrt{1}/\sqrt{4} = 0.5\), so \(\Delta x = -1.5\). The new averages are \(E[g^2] = 0.5 \cdot 4 + 0.5 \cdot 9 = 6.5\) and \(E[\Delta x^2] = 0.5 \cdot 1 + 0.5 \cdot 2.25 = 1.625\).
2. Suppose the next gradient is \(0.5\). The quotient is \(\sqrt{1.625}/\sqrt{6.5} = 1.2748/2.5495 = 0.5\), so \(\Delta x = -0.25\). The averages become \(E[g^2] = 3.375\) and \(E[\Delta x^2] = 0.844\).
3. Suppose the next gradient is \(0.1\). The quotient is \(\sqrt{0.844}/\sqrt{3.375} = 0.9187/1.8371 = 0.5\), so \(\Delta x = -0.05\).

The quotient is stable at about \(0.5\) here because the ratio of accumulated step and gradient scales is stable; with a real gradient sequence it drifts as one average outruns the other.

## Behaviour

The adaptive step has three practical consequences. A coordinate with a long history of large gradients has a large denominator and takes small steps, so steep directions are not overshot. A coordinate with small gradients takes relatively larger steps, so flat directions still make progress. Because the step is a ratio of two quantities with the same kind of scale history, the method needs no global learning rate and behaves similarly when the objective is multiplied by a constant.

The ratio measures the agreement between the recent gradient magnitude and the recent step magnitude. It does NOT measure curvature. A running average of squared gradients records how large the gradients have been, not how fast they change; on a linear objective the gradients are constant and the ratio still adapts. The curvature reading is a common error and the reason the update is sometimes described as a second-order method, which it is not.

The accumulators can also be read as a memory of step size. Early in training both averages are small and the quotient is dominated by \(\varepsilon\), so the first steps are small; as the averages build the step settles to the scale that keeps gradient and update magnitudes comparable. Decaying \(\rho\) towards zero shortens that memory, and a very small \(\rho\) makes the method react sharply to the last gradient alone.

## Worked example

Run one Adadelta step with decay \(0.9\) on a gradient of \(2\), starting from zero accumulators.

**Step 1. Gradient accumulator.** \(E_g=0.9(0)+0.1(4)=0.4\), so the root is \(0.632\).

**Step 2. Parameter accumulator.** \(E_x=0\) at the first step, so its root is \(0\) and the update is \(0\cdot2/0.632=0\).

**Step 3. Consequence.** The first step does nothing and the accumulators have to build before movement starts.

**Answer.** Adadelta is slow to start, and the first few steps are near zero by construction.

**Check.** On the second step the parameter accumulator is nonzero and the update becomes comparable to the root of the ratio, which is the dimensionally consistent step.

## Derivation

Adadelta divides the root-mean-square gradient by the root-mean-square of recent updates, which makes the step dimensionless. That removes the global learning rate, at the cost of a start-up phase while the update accumulator is still zero.

### Common mistake

Setting a large epsilon to avoid division by zero, then expecting the same behaviour. The epsilon then dominates the early steps and changes the effective rate.
