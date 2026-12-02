# Saddle points

A saddle point is a pair where neither player can improve by moving alone. The first block is minimal in its own direction and the second is maximal in its own, so the point is a minimum in one subspace and a maximum in another.

## The defining inequalities

For every admissible first coordinate and every admissible second coordinate, the value at the pair is no larger than the value after changing only the second, and no smaller than the value after changing only the first. The two inequalities hold together and neither implies the other.

## First-order form

When the sets are open the gradient with respect to the first block vanishes and the gradient with respect to the second vanishes too. The Hessian is then indefinite: it has both negative and positive curvature, which is why a saddle is stationary but not an extremum.

## Existence

A convex-concave function on compact convex sets has a saddle point, and the minimax value equals the maximin value. Removing compactness or convexity can leave the inequality strict, so the value exists only in the limit.

To check your understanding, compare along the first block, set both block gradients to zero and require convex-concave structure.

A saddle point is the equilibrium of a two-block problem, and the indefinite Hessian is its signature rather than a defect.

## Worked example

For \(L(x,y) = x^2 - y^2\), find a saddle point.

**Step 1.** For fixed \(y\), \(L\) is minimised over \(x\) at \(x = 0\), giving \(-y^2\).

**Step 2.** For fixed \(x\), \(L\) is maximised over \(y\) at \(y = 0\), giving \(x^2\).

**Step 3.** The point \((0,0)\) satisfies both: \(L(x, 0) = x^2 \ge 0 = L(0,0)\) and \(L(0,y) = -y^2 \le 0 = L(0,0)\).

**Answer.** \((0,0)\) is a saddle point, with \(L(0,0) = 0\).

**Check.** Along the \(x\)-axis the function increases in both directions, and along the \(y\)-axis it decreases; the surface is a horse's saddle.

## Derivation

A point \((x^\star, y^\star)\) is a saddle point of \(L\) when
\[
L(x^\star, y) \le L(x^\star, y^\star) \le L(x, y^\star)
\]
for all \(x, y\). For a convex-concave \(L\) — convex in \(x\), concave in \(y\) — a saddle point exists under mild conditions and satisfies the two coupled inclusions \(0 \in \partial_x L\) and \(0 \in \partial_y(-L)\). The saddle-point formulation generalises the KKT conditions: the Lagrangian of a convex program is convex in the primal variables and affine, hence concave, in the multipliers, and its saddle points are exactly the primal-dual optimal pairs. The minimax inequality \( \max_y \min_x L \le \min_x \max_y L \) always holds; equality, which makes the saddle value well defined, is the content of a minimax theorem.

### Common mistake

Calling any stationary point a saddle point. Stationarity in both variables is necessary but not sufficient; the inequality against both coordinates is the definition, and a local saddle of a non-convex function need not be a global one.
