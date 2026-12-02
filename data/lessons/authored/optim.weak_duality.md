# Weak duality

Weak duality says the dual objective at any dual-feasible point is at most the primal objective at any primal-feasible point. It holds without convexity and without constraint qualifications, which makes it the most reliable inequality in optimization. Its practical use is as a stopping rule: a small gap certifies near-optimality.

## Comparing bounds

Evaluate the primal objective at a feasible point and the dual function at a feasible multiplier vector. Weak duality guarantees the second number is not larger. The difference is the duality gap at that pair, and it bounds how far the feasible point can be from optimal.

## Testing a dual-feasible pair

A multiplier vector is dual feasible when its sign restrictions match the primal constraint directions. Given such a vector, the dual value can be computed, and it must not exceed any feasible primal value. A violation means one of the two points is not feasible or the dual was transcribed incorrectly.

## Reading the sign of the gap

The gap is non-negative by construction. A negative computed gap therefore indicates an error, not a discovery. A zero gap with both points feasible certifies that both are optimal, which is the strongest conclusion available from a single pair.

Weak duality is a free certificate. It needs no convexity, no solver and no convergence theory, only feasibility on both sides and one evaluation.

## Worked example

Check weak duality on the pair "minimise \(2x_1+3x_2\) subject to \(x_1+x_2\ge4\), \(x_1+3x_2\ge6\), \(x\ge0\)" and its dual "maximise \(4y_1+6y_2\) subject to \(y_1+y_2\le2\), \(y_1+3y_2\le3\)".

**Step 1. Take a dual feasible point.** \(y=(0,1)\) satisfies \(0+1\le2\) and \(0+3\le3\), with value \(6\).

**Step 2. Take a primal feasible point.** \(x=(6,0)\) satisfies both constraints, with value \(12\).

**Step 3. Compare.** \(6\le12\).

**Step 4. Repeat at the optima.** \(y=(1.5,0.5)\) gives \(9\), and \(x=(3,1)\) gives \(9\).

**Answer.** Every dual value is a lower bound, and at the optimum the bound is tight.

**Check.** A dual point with value above the primal optimum cannot exist; trying \(y=(2,0.5)\) violates \(y_1+y_2\le2\).

## Theorem

For any primal feasible \(x\) and any dual feasible \(y\), the dual value is at most the primal value. The proof is one substitution: the dual constraints make the dual objective a lower bound on the Lagrangian, and the Lagrangian at a primal feasible point is at most the primal objective.

### Common mistake

Expecting the gap to close automatically. Weak duality always holds; equality needs convexity and a constraint qualification, which is a separate theorem.
