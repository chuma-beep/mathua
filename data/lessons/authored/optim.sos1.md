# SOS1 constraints

A special ordered set of type one allows at most one of a group of variables to be nonzero. It expresses a choice among alternatives without introducing a binary for each alternative.

## The set

The solver enforces that at most one member of the ordered set is nonzero. The variables are ordered, so a branching rule can split the set by position rather than by value.

## Against big-M

An SOS1 branch is often stronger than a binary switch because the branching decision uses the order. The model also avoids a large constant, which removes one source of numerical weakness.

## The modelling fit

Piecewise linear functions and disjunctive choices are the natural uses. A piecewise function is written as a convex combination of breakpoints with an SOS1 set on the segments, which keeps the model convex.

To check your understanding, allow one nonzero, compare bound strength and write a piecewise function.

An SOS1 set is a modelling device for exclusive choice, and its advantage over big-M is a branching rule that uses the order.

## Worked example

A warehouse is either northern or southern, with capacity constraints depending on the choice. Let \(y_1, y_2\) indicate which is open, with \(y_1 + y_2 = 1\).

**Step 1.** A big-M model writes each capacity as \(f_i \le C_i + M(1 - y_i)\), with one binary per warehouse.

**Step 2.** An SOS1 model declares \(\{y_1, y_2\}\) special ordered with at most one nonzero, so the solver branches by splitting the ordered set rather than by fixing a single variable.

**Step 3.** If the LP relaxation gives \(y = (0.6, 0.4)\), the SOS1 branch divides the set into \(\{y_1\}\) and \(\{y_2\}\), producing two disjoint subproblems.

**Answer.** The SOS1 formulation removes \(M\) from the constraints entirely and lets the branching rule exploit the structure.

**Check.** Both branches are feasible and cover the fractional point's neighbourhood, so no solution is lost by the split.

## Derivation

An SOS1 set is a set of variables of which at most one may be nonzero. It is not a linear constraint in general, so it is handled by the branch-and-bound engine: a fractional solution with two nonzero members is split by ordering the members and branching on a prefix. The main advantage over big-M is numerical: no large constant enters the matrix, and the LP relaxation stays tight because the disjunction is expressed only through the branching rule. Some solvers accept SOS1 sets directly; others require the reformulation.

### Common mistake

Adding SOS1 to a model that still needs the constraint to hold in the LP relaxation. An SOS1 set does nothing to the LP relaxation until branching; if the relaxation matters for the bound, a big-M or convex-hull formulation is stronger.
