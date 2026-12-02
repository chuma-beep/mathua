# Robust minimax design

Robust design replaces a point estimate of the data with a set of plausible values. The design is chosen to minimise the worst loss over that set, which turns a single optimisation into a minimax problem over the uncertainty.

## The uncertainty set

The set encodes what the modeller is willing to assume: a box, a ball or a polytope. A larger set buys a stronger guarantee and a worse average performance, and that trade is the main design decision.

## Tractability

A linear loss over a box or a ball keeps the worst case computable in closed form, and the resulting problem stays linear or conic. An arbitrary nonlinear loss over a general set usually makes the inner maximum intractable.

## Conservatism

The worst case is often attained at a corner the data will never produce. Tempering the set, or penalising the deviation from the nominal solution, is how practitioners avoid a design that is safe and useless.

To check your understanding, choose box, ball or polytope, keep the inner maximum closed form and locate the worst-case corner.

A robust minimax design is only as meaningful as its uncertainty set, so the set deserves more scrutiny than the solver.

## Worked example

Choose \(x\) to minimise the worst-case squared error \((x - a)^2\) over \(a \in [1, 2]\).

**Step 1.** For fixed \(x\), the worst case is at the endpoint farther from \(x\): the maximum of \((x-1)^2\) and \((x-2)^2\).

**Step 2.** The two are equal when \(x = 1.5\), and both equal \(0.25\).

**Step 3.** For \(x < 1.5\) the right endpoint dominates and the value decreases as \(x\) grows; for \(x > 1.5\) the left endpoint dominates and the value increases.

**Answer.** \(x^\star = 1.5\) with worst-case error \(0.25\), compared with \(0\) for the nominal centre \(a = 1.5\).

**Check.** At \(x = 1.5\), both endpoints give \(0.25\), so the maximum is \(0.25\); at \(x = 1\) the worst case \((1-2)^2 = 1\) is worse.

## Derivation

The robust problem is \(\min_x \max_{a \in U} f(x,a)\). When \(f\) is convex in \(x\) and the uncertainty set \(U\) is compact, the maximum over \(a\) is a convex function of \(x\) and the problem is a convex program. Interchanging the two operations is justified by Sion's minimax theorem when \(U\) is convex and \(f\) is concave in \(a\); here \(f\) is convex in \(a\), so the maximum sits at an extreme point of \(U\) and no interchange is needed. For a continuous interval the extreme points are the endpoints, which reduces the robust problem to two ordinary constraints.

### Common mistake

Robustifying against the centre of the uncertainty set. The centre is the nominal value, and the entire point of the robust formulation is that the worst case occurs at the boundary, so a solution tuned to the centre has no robustness guarantee at all.
