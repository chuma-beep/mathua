# Path-following methods

A path-following method takes damped Newton steps to stay near the central path while the barrier parameter falls. A neighbourhood condition bounds how far a point may stray from the path.

## The neighbourhood

A point lies in the neighbourhood when every slack-multiplier product is between one minus theta and one plus theta times mu. The threshold theta is small, often a tenth.

## The damped step

A full Newton step can leave the neighbourhood. The method scales the step by the largest factor that keeps every product inside the bounds.

## The reduction

After a step the parameter becomes sigma times mu with sigma below one. The gap falls by roughly the same factor, so the iteration count grows with the logarithm of the required accuracy.

To check your understanding, compute a lower product bound, compare a product with the bound and apply the reduction factor.

Path following is the practical face of the central path: a neighbourhood, a damped Newton step and a fixed reduction.

## Worked example

Follow the central path for "minimise \(x\) subject to \(x\ge1\)" from \(t=1\) to \(t=100\).

**Step 1. Start.** At \(t=1\) the barrier minimiser is \(x=2\).

**Step 2. Increase \(t\) by a factor of ten.** At \(t=10\) the target is \(x=1.1\); one Newton step on the barrier objective from \(x=2\) reaches it because the barrier problem is one-dimensional and smooth here.

**Step 3. Increase again.** At \(t=100\) the target is \(1.01\), again one Newton step.

**Answer.** Two outer iterations take the gap from \(1\) to \(0.01\), with a Newton step at each parameter.

**Check.** The same geometric progression appears in higher dimensions, where each parameter increase costs a small constant number of Newton steps rather than one.

## Theorem

A path-following method keeps every iterate inside a neighbourhood of the central path and increases \(t\) by a fixed factor. The number of outer iterations to reach accuracy \(\epsilon\) is \(O(\log(1/\epsilon))\), and each iteration solves one Newton system.

### Common mistake

Jumping to a very large \(t\). The Newton step then starts far from the new target and the iterate leaves the neighbourhood, which costs more total work than a geometric schedule.
