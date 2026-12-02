# AdamW optimization

## Decoupled decay

AdamW separates weight decay from the adaptive gradient update. The decay term shrinks the weights directly instead of adding a penalty to the gradient.

Decoupling changes the effective regularization. The decay acts on every weight in the same way, independent of the gradient history.

## The adaptive step

The adaptive step uses the first and second moment estimates. In the simplest case the step is the learning rate times the normalized gradient. The normalization keeps the step size under control.

The adaptive step and the decay term are computed separately and then subtracted from the weight. Keeping them separate is the defining feature of AdamW.

## The combined update

The new weight is the old weight minus the adaptive step minus the decay term. A larger decay rate or a larger weight produces a larger decay term.

Check the signs. Both terms reduce the weight in the usual formulation, so the new weight is smaller than the old weight when the gradient is positive.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (AdamW decouples the weight decay from the gradient)

AdamW applies $w\leftarrow w-\eta\lambda w$ separately from the adaptive update, whereas L2 regularisation inside Adam adds $\lambda w$ to the gradient and then divides it by $\sqrt{\hat v}$, so the effective decay is scaled by the inverse second moment and is not uniform across coordinates.

## Proof

With L2, the gradient becomes $g+\lambda w$; after the adaptive scaling the update contains $\eta\lambda w/\sqrt{\hat v}$, which depends on the coordinate's gradient history. Decoupling removes $w$ from the moment estimates entirely, so the shrinkage is exactly $\eta\lambda$ per step for every coordinate, recovering the behaviour of plain weight decay in SGD.

## Worked example

**Step 1.** $\eta=0.001$, $\lambda=0.1$, so the decay factor per step is $0.9999$.
**Step 2.** A weight of 10 decays to $10(0.9999)^{1000}=9.05$ after a thousand steps.
**Step 3.** Under coupled L2 with $\hat v=0.01$ the decay term would be $100$ times larger.

**Answer.** decay to $9.05$ after 1000 steps, uniform across coordinates.

**Check.** The factor $(1-\eta\lambda)^k$ is independent of the gradients, which is exactly the property the coupled form loses.

### Common mistake

assuming AdamW and Adam with L2 are equivalent; the difference is largest for the coordinates with small gradients.
