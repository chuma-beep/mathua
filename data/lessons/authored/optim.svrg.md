# Stochastic variance-reduced gradients

Full gradients are accurate and expensive. A sample gradient is cheap and noisy. SVRG keeps a snapshot of the parameters and a snapshot gradient, then corrects each sample gradient against the snapshot.

## The snapshot correction

At a snapshot point the method computes one full gradient. A later sample gradient is corrected by subtracting the snapshot gradient of the same sample and adding the full snapshot gradient. The correction leaves the expected value unchanged and removes most of the noise near the snapshot.

## The inner loop

Each inner step draws one sample, forms the corrected gradient and takes a gradient step. The snapshot is refreshed after a fixed number of inner steps, usually once per pass over the data. The refresh cost is one full gradient for every pass.

## The variance argument

The corrected gradient is unbiased because the two snapshot terms cancel in expectation. Its variance shrinks as the iterate approaches the snapshot, so the method behaves like a full gradient method near the solution while paying a sample cost per step.

To check your understanding, subtract the sample snapshot gradient, draw one sample and cancel in expectation.

A variance-reduced method buys a lower noise floor with memory for two vectors and one periodic full pass, which is a good trade when the sample count is large.

## Worked example

One SVRG epoch on two samples with gradients \(g_i(w)=w-x_i\), \(x=(1,5)\), snapshot \(\tilde w=3\).

**Step 1. Snapshot gradient.** \(\nabla f(3)=\tfrac12(2)+\tfrac12(-2)=0\).

**Step 2. First step.** Sample \(x=1\): the estimator is \((w-1)-(3-1)+0=w-3\). At \(w=3\) this is \(0\), so no step is taken on this sample.

**Step 3. Second step.** Sample \(x=5\): the estimator is \((w-5)-(3-5)+0=w-3\), again zero at \(w=3\).

**Answer.** At the snapshot the method sees no direction, because \(3\) already minimises the average.

**Check.** Start at \(w=1\) instead: the snapshot gradient is still \(0\), and the estimator at \(w=1\) for sample 5 is \((1-5)-(-2)=-2\), which moves \(w\) upward.

## Theorem

SVRG converges linearly with a constant step for strongly convex smooth objectives, with the cost of one snapshot pass plus \(O(1)\) sample gradients per iteration. The variance of the estimator is proportional to the squared distance from the snapshot.

### Common mistake

Skipping the snapshot pass. Without the full gradient the correction has nothing to subtract, and the variance reduction disappears.
