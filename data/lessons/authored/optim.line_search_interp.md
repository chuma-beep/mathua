# Interpolation line search

A line search chooses a step length along a descent direction. An interpolation search fits a low-degree polynomial to the values already sampled and takes its minimiser as the next trial.

## The first trial

The initial step comes from the previous iteration or from a unit step. A quadratic fit through the value and slope at zero and the value at the trial gives the next candidate in closed form.

## The safeguards

The interpolation is bracketed by a minimum and maximum step, so a bad fit cannot produce a wild trial. A cubic fit replaces the quadratic once two points are available.

## The acceptance test

A trial is accepted when it satisfies sufficient decrease and, for a quasi-Newton method, the curvature condition. Interpolation continues until both hold or the interval collapses.

To check your understanding, reuse the previous step, bracket the step and check sufficient decrease.

An interpolation line search spends a few function values to find a step that satisfies the same conditions a bisection would reach more slowly.

## Worked example

A line search evaluates \(\phi(0) = 10\), \(\phi'(0) = -6\) and \(\phi(1) = 5\) for \(\phi(\alpha) = \alpha^2 - 6\alpha + 10\).

**Step 1.** Fit the quadratic \(q(\alpha) = \phi(0) + \phi'(0)\alpha + c\alpha^2\) through the three data.

**Step 2.** From \(q(1) = 5\): \(10 - 6 + c = 5\), so \(c = 1\).

**Step 3.** The minimiser of \(q\) is \(\alpha^\star = -\phi'(0)/(2c) = 6/2 = 3\).

**Step 4.** Since \(\phi\) is this quadratic, \(\alpha = 3\) is the exact minimiser, with \(\phi(3) = 9 - 18 + 10 = 1\).

**Answer.** The interpolated step is \(3\), and it reduces \(\phi\) from \(10\) to \(1\).

**Check.** \(\phi'(3) = 2(3) - 6 = 0\), confirming the minimum.

## Derivation

A line search chooses a step \(\alpha\) along a descent direction \(p\), with \(\phi(\alpha) = f(x + \alpha p)\). Given \(\phi(0)\), \(\phi'(0) < 0\) and one trial value \(\phi(\alpha_0)\), the quadratic interpolant has
\[
\alpha^\star = \frac{-\phi'(0)\,\alpha_0^2}{2\left(\phi(\alpha_0) - \phi(0) - \phi'(0)\alpha_0\right)} ,
\]
which for the example gives \(3\). The step is accepted when it satisfies the Wolfe conditions, sufficient decrease and curvature, and otherwise the bracket is updated and a new interpolant is fitted. Interpolation converges faster than bisection because it uses the slope as well as the value.

### Common mistake

Accepting an interpolated step that satisfies decrease but not the curvature condition. A step that is too short still decreases the function, but the next iteration starts with almost the same slope and the method crawls.
