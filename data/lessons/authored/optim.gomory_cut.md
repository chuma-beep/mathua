# Gomory cuts

A Gomory cut is derived from a row of the optimal simplex tableau. It removes the current fractional solution without cutting off any integer point, so it strengthens the relaxation exactly where it is weak.

## The derivation

The tableau expresses a basic variable as an integer part plus a fractional part of the nonbasic variables. A fractional right-hand side forces a rounding argument, and the resulting inequality holds for every integer point.

## The separation

Each fractional basic variable yields one candidate cut, so a node can generate several. Choosing the deepest cut is a heuristic that correlates with bound improvement.

## Numerical care

The coefficients of repeated cuts grow and the tableau becomes ill-conditioned. Modern solvers limit the cut rounds and remove cuts that are no longer useful, which keeps the basis stable.

To check your understanding, read a tableau row, take each fractional basic and limit cut rounds.

A Gomory cut is a rounding argument read off the tableau, and its weakness is numerical growth rather than a lack of validity.

## Worked example

The LP \(\max 5x_1 + 4x_2\) subject to \(6x_1 + 4x_2 + s = 13\) has a tableau row \(x_1 + \tfrac23 x_2 + \tfrac16 s = \tfrac{13}{6}\) with \(x_1\) basic.

**Step 1.** Split each coefficient into integer and fractional part: \(x_1\) has fractional part \(0\), \(x_2\) has \(\tfrac23\), \(s\) has \(\tfrac16\), and the right-hand side has \(\tfrac16\).

**Step 2.** The Gomory fractional cut is \(\tfrac23 x_2 + \tfrac16 s \ge \tfrac16\).

**Step 3.** Multiply by \(6\): \(4x_2 + s \ge 1\).

**Step 4.** Check the integer feasible points. At \((x_1,x_2) = (2,0)\), \(s = 1\), so the left side is \(1 \ge 1\), satisfied. At \((1,1)\), \(s = 3\), left side \(7 \ge 1\), satisfied. The fractional point \(x_1 = 13/6\), \(x_2 = 0\), \(s = 0\) gives \(0 \ge 1\), violated.

**Answer.** The cut removes the fractional optimum and keeps every integer point.

**Check.** The cut is exactly the statement that the basic variable's fractional part cannot be absorbed, and substituting any integer solution leaves a non-negative residue.

## Derivation

For a pure integer program in tableau form, a row reads \(x_B + \sum_j \bar a_j x_j = \bar b\) with \(x_B\) basic. Writing \(\bar a_j = \lfloor \bar a_j \rfloor + f_j\) and \(\bar b = \lfloor \bar b \rfloor + f_0\), integrality of the left side forces \(\sum_j f_j x_j\) to be an integer, so either it is zero or at least one. The cut \(\sum_j f_j x_j \ge f_0\) for \(0 < f_0 < 1\) follows from \(x_B + \sum_j \lfloor \bar a_j\rfloor x_j \le \lfloor \bar b\rfloor\), which any integer solution satisfies. Repeated cuts converge finitely for a pure integer program, which is Gomory's finiteness theorem.

### Common mistake

Forgetting the slack columns in the cut. The row is an identity across all columns, and omitting a slack variable produces an inequality that can cut off integer feasible points.
