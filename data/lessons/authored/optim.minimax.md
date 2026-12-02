# Minimax problems

A minimax problem asks for a choice that is good against the worst case. The objective is written as the minimum over one block of variables of the maximum over another, and the two blocks pull in opposite directions.

## The outer and inner problem

For each choice of the first block the inner problem maximises over the second. The outer objective is that maximum, and the solver minimises it. The inner maximum is usually not smooth, so a minimax problem inherits kinks even when the underlying functions are smooth.

## When the orders commute

Swapping the two operations is not free in general. A minimax inequality always holds in one direction, and equality needs a convex-concave structure, a compact set and a continuity condition. Without equality a minimax point and a saddle point are different objects.

## Why the formulation appears

Worst-case design, robust regression and game theory all produce an inner adversary. Writing the adversary explicitly keeps the guarantee visible: the reported value is attained against a concrete worst case rather than an average.

To check your understanding, fix the first block, state the one-sided inequality and model adversarial uncertainty.

A minimax problem is the right model whenever the uncertainty is adversarial, and the inner maximum is the price of the guarantee.

## Worked example

Minimise \(\max(x^2,\ (x - 2)^2)\) over the real line.

**Step 1.** The two quadratics are equal when \(x^2 = (x-2)^2\), so \(x = 1\).

**Step 2.** At \(x = 1\) both values are \(1\).

**Step 3.** For \(x < 1\) the second term dominates and is decreasing toward \(x = 1\), so the maximum falls as \(x\) rises; for \(x > 1\) the first term dominates and rises. Hence \(x = 1\) is the minimiser.

**Answer.** \(x^\star = 1\) with minimax value \(1\).

**Check.** Any \(x\) has \(\max(x^2, (x-2)^2) \ge \tfrac12(x^2 + (x-2)^2) = (x-1)^2 + 1 \ge 1\), so no smaller value is possible.

## Derivation

The problem \(\min_x \max_i f_i(x)\) is convex when every \(f_i\) is convex, because a maximum of convex functions is convex. It is equivalent to the constrained problem \(\min t\) subject to \(f_i(x) \le t\) for all \(i\), which is a standard convex program with one extra variable and one constraint per component. In the example the epigraph form is \(\min t\) with \(x^2 \le t\) and \((x-2)^2 \le t\); the two parabolas meet at \(x = 1\) where their common value is smallest, and that tangency is the geometric meaning of the optimum: the active constraints meet and no component can be lowered by moving \(x\).

### Common mistake

Minimising the average of the components. That solves a different problem: an average can be small while one component is large, which is exactly the case minimax exists to prevent.
