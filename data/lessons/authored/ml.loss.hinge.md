# Hinge loss

## Margin

The margin of a classifier is the label times the score. A positive margin means the prediction is on the correct side. A margin of at least one is required for zero hinge loss.

The margin combines the true label and the score into one number. It is not the same as the score alone.

## Loss

Hinge loss is the maximum of zero and one minus the margin. A margin above one contributes no loss. A margin below one contributes a positive penalty that grows as the margin becomes more negative.

The loss is piecewise linear. It punishes confident mistakes more than uncertain correct predictions.

## Subgradient

The subgradient of hinge loss with respect to the score is negative label when the margin is below one, and zero otherwise. At the margin equal to one the subgradient is set-valued, and either endpoint can be used.

The subgradient drives the update. A zero subgradient means the example is already correct with a sufficient margin and does not move the classifier.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (the hinge loss produces a margin)

$\ell(y,f)=\max(0,1-yf)$ for $y\in\{-1,+1\}$ is zero once the margin $yf\ge1$, and its subgradient is $-y$ in the violating region and 0 outside; minimising it with an $L^2$ penalty gives the support vector machine.

## Proof

The function is piecewise linear with a kink at $yf=1$: for $yf<1$ the derivative with respect to $f$ is $-y$, for $yf>1$ it is zero. Adding $\lambda\|w\|^2$ and minimising yields the SVM objective, whose optimum depends only on the points with $y_if_i\le1$, the support vectors, because all others contribute nothing to the gradient.

## Worked example

**Step 1.** $y=1$, scores $f=0.5$ and $f=2$.
**Step 2.** First: $\max(0,1-0.5)=0.5$; second: $\max(0,1-2)=0$.
**Step 3.** A point with $y=-1$, $f=0.3$ has margin $-0.3$ and loss $1.3$.

**Answer.** losses $0.5$, $0$, $1.3$.

**Check.** Only the first and third points have nonzero loss, so only they appear in the SVM dual, which is the sparsity the algorithm exploits.

### Common mistake

using hinge loss and then interpreting the output as a probability; the score is a margin, and converting it to a probability needs a separate calibration step.
