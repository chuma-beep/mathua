# Per-coordinate step sizes

A single global rate must accommodate the largest gradient in any coordinate. Per-coordinate rates let each coordinate move at its own scale.

## The diagonal scaling

Each coordinate divides its gradient by a coordinate-specific statistic, usually a root-mean-square. The resulting step is invariant to a rescaling of that coordinate's features.

## The condition number

Diagonal scaling improves the effective condition number when the Hessian is dominated by its diagonal. It cannot fix rotation, where the large curvature lies off the diagonal.

## The cost

The method stores one statistic per coordinate, which is the same order as the parameters. The arithmetic per step is linear, so the overhead is small compared with the gradient itself.

To check your understanding, scale each coordinate, improve the diagonal case and store one statistic.

Per-coordinate scaling is the reason adaptive methods work well on sparse features, where most coordinates are updated rarely and a global rate would be set by the few dense ones.

## Worked example

Compare a global and a per-coordinate rate when one coordinate has gradients a hundred times larger.

**Step 1. Global rate.** A rate stable for the large coordinate is \(0.01\), which makes the small coordinate crawl.

**Step 2. Per-coordinate.** Dividing each coordinate by its own root-mean-square gives both coordinates a comparable effective step.

**Step 3. Consequence.** The small coordinate makes the same relative progress as the large one instead of a hundredth of it.

**Answer.** Per-coordinate normalisation removes the scale difference, which is the main reason adaptive methods help on uneven problems.

**Check.** With equal coordinate scales the per-coordinate method reduces to a global rate.

## Theorem

The per-coordinate rate is equivalent to a diagonal preconditioner built from the gradient history. Its regret bound replaces the global gradient norm by the sum of the coordinate norms, which is never worse and can be much better.

### Common mistake

Assuming adaptivity fixes conditioning caused by coupling between coordinates. A diagonal method cannot see a rotated valley, and a full preconditioner is still needed there.
