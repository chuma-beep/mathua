# Big-M formulations

A big-M formulation switches a constraint on or off with a binary variable. The constant M must be large enough to make the constraint vacuous when the switch is off and as small as possible for the relaxation.

## The mechanism

The constraint is written with an extra term equal to M times the binary. When the binary is zero the constraint binds, and when it is one the right-hand side is pushed beyond any feasible value.

## The choice of M

A valid M comes from a bound on the constraint activity, which needs a separate analysis. An arbitrarily large M keeps the model correct but makes the relaxation weak and invites numerical trouble.

## Tightening

Per-constraint bounds, indicator constraints and perspective reformulations all reduce the effective M. The reformulation is often the difference between a model that solves and one that does not.

To check your understanding, add a binary switch, derive an activity bound and use per-row bounds.

Big-M is a modelling convenience whose entire quality lies in the tightness of the constant.

## Worked example

Model "either \(x \le 3\) or \(x \ge 7\)" with \(x \in [0,10]\) and a binary \(z\), using \(M = 10\):
\[
x \le 3 + 10(1 - z), \qquad x \ge 7 - 10z .
\]

**Step 1.** With \(z = 0\): \(x \le 13\) and \(x \ge 7\), so the lower branch is active and \(x \in [7,10]\).

**Step 2.** With \(z = 1\): \(x \le 3\) and \(x \ge -3\), so the upper branch is active and \(x \in [0,3]\).

**Step 3.** The two cases cover the intended union and nothing outside it.

**Answer.** With \(M = 10\), exactly one branch is active in each case, and both are inactive in none.

**Check.** With \(M = 4\) instead, \(z = 1\) gives \(x \ge 3\) as well as \(x \le 3\), so only \(x = 3\) is feasible and the disjunction is lost.

## Derivation

A big-M formulation encodes a logical disjunction by adding a binary variable and a bound large enough to switch each constraint off. For a constraint \(a^\top x \le b\) that must hold only when \(z = 1\), the form \(a^\top x \le b + M(1 - z)\) is valid when \(M \ge \max_x a^\top x - b\) over the box. The relaxation of the resulting MIP is weak when \(M\) is much larger than necessary, because the solver can satisfy the constraint with a small fractional \(z\), so the tightest valid \(M\) is preferred.

### Common mistake

Choosing a round number for \(M\) without checking it against the variable bounds. Too small makes the formulation exclude feasible points; too large weakens the relaxation and can make the model numerically unstable.
