# The Wolfe conditions

The Wolfe conditions pair sufficient decrease with a curvature condition. The first ensures progress, the second ensures the step is long enough that the slope has flattened appreciably. Together they guarantee that a quasi-Newton update based on the step keeps its curvature approximation positive definite.

## Testing the curvature condition

The curvature condition compares the slope at the trial point with the slope at the current point, scaled by a constant near one. It requires the new slope to be at least that fraction of the old slope, which rules out steps that stop in a steep part of the descent. The test needs the gradient at the trial point.

## Testing both conditions

A step is Wolfe-acceptable when it satisfies the decrease inequality and the curvature inequality at the same time. The intervals of acceptable sizes can be empty for some constants, which is why the constants are chosen with a gap between them. Checking both is two inequalities and one extra gradient.

## Choosing a valid step

A bracketing search finds an interval containing acceptable sizes, then shrinks it while maintaining the bracket. The result satisfies both conditions by construction. For a quadratic, the exact minimizing step satisfies them for any admissible constants, which is a useful check on an implementation.

The curvature condition is what makes a line search compatible with BFGS. It costs one extra gradient and buys a stable curvature update.

## Worked example

Check the Wolfe conditions at \(\alpha=0.5\) for \(f(x)=x^2\), \(x=2\), \(p=-4\), \(c_1=0.1\), \(c_2=0.9\).

**Step 1. Sufficient decrease.** The accepted point is \(x=0\) with \(f(0)=0\), and the bound is \(4+0.1\cdot 0.5\cdot(-16)=3.2\). The first condition holds.

**Step 2. Curvature.** The new slope is \(f'(0)\cdot p=0\cdot(-4)=0\), and the requirement is at least \(c_2\,g^\top p=0.9\cdot(-16)=-14.4\). Since \(0\ge-14.4\), the second condition holds.

**Step 3. Interpret.** The slope has become much less negative, so the step went far enough that the direction is nearly exhausted.

**Answer.** Both conditions are satisfied, so \(\alpha=0.5\) is a Wolfe step.

**Check.** At \(\alpha=0.25\) the new point is \(x=1\), slope \(2\cdot(-4)=-8\), which also satisfies \(-8\ge-14.4\), so the acceptable interval is wide.

## Theorem

For a continuously differentiable function bounded below along the direction, a step satisfying the Wolfe conditions exists. With \(c_1<c_2<1\), every accumulation point of a Wolfe line-search method satisfies the first-order necessary conditions.

### Common mistake

Forgetting \(c_1<c_2\). With the constants reversed the two inequalities can exclude each other and no step is ever accepted.
