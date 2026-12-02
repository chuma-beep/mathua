# Regret bounds for adaptive methods

An adaptive method can be analysed by regret against the best fixed comparator. The bound separates the cost of the gradient scale from the cost of the number of steps.

## The regret definition

Regret is the accumulated loss of the method minus the loss of the best fixed point in hindsight. A sublinear bound means the average regret vanishes, so the method approaches the best comparator.

## The adaptive bound

The bound depends on the square root of the accumulated squared gradients and on the square root of the number of steps. Coordinates with a large history contribute more, which is why the method suits uneven scales.

## Reading the bound

A bound that grows with the gradient scale explains why adaptive methods tolerate poorly scaled data. It also shows the limit: the price is logarithmic factors and a dependence on the comparator norm.

To check your understanding, sum the loss difference, use accumulated squares and explain scale tolerance.

Regret is the right lens for online and stochastic optimisation because it compares against the best fixed choice rather than against a solution the method never sees.

## Worked example

Apply the AdaGrad regret bound to a sequence of a thousand gradients bounded by \(2\) in a box of diameter \(1\).

**Step 1. Bound.** Regret is at most \(D\sqrt{\sum \|g_t\|^2}=1\cdot\sqrt{1000\cdot4}\approx63\).

**Step 2. Average.** The per-step regret is about \(0.063\).

**Step 3. Compare.** A fixed-rate method has a similar order, and the adaptive bound sharpens when the gradients are sparse.

**Answer.** The bound holds for every sequence, not just the observed one.

**Check.** With sparse gradients the accumulated squared norm is much smaller, and the bound shrinks accordingly.

## Theorem

For convex losses and a box of diameter \(D\), AdaGrad with rate \(\eta\) has regret \(O(D\sqrt{\sum_t\|g_t\|^2})\), which is \(O(\sqrt T)\) in the worst case and better on sparse data. The bound needs no knowledge of the horizon.

### Common mistake

Reading the bound as a prediction of the observed regret. It is a worst-case guarantee over sequences, and a run on friendly data can be far below it.
