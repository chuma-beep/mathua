# Limits of piecewise functions

A piecewise function changes its rule at a boundary. Its limit there depends on what each side approaches, not on the value assigned at the boundary. The two one-sided limits decide everything.

## Approach from each side

Evaluate the left-hand limit with the rule that governs inputs below the boundary. Evaluate the right-hand limit with the rule above it. The boundary value itself is irrelevant to either limit, because a limit describes the approach, not the arrival.

If both one-sided limits agree, the two-sided limit exists and equals that common value. If they disagree, the limit does not exist, even though both one-sided limits do. A jump in the graph is exactly this disagreement.

## The boundary itself

The function may be defined at the boundary, undefined there, or defined with a value that matches neither side. None of those choices changes the limit. They only affect continuity.

Continuity at the boundary requires three things: the limit exists, the function is defined there, and the two agree. A removable gap can be repaired by redefining one point; a jump cannot be repaired by changing a single value.

## Choosing a constant

Many piecewise problems ask for the constant that makes the pieces meet. Compute both one-sided limits, set them equal, and solve for the unknown. The result is the value that removes the jump.

Check the answer by substituting it back into both branches. If the two heights now match, the function is continuous. If they do not, the algebra or the branch assignment is wrong.

## Theorem (Limits at a breakpoint)

Let \(f\) be defined on both sides of \(a\). Then \(\lim_{x \to a} f(x)\) exists if and only if the one-sided limits \(\lim_{x \to a^{-}} f(x)\) and \(\lim_{x \to a^{+}} f(x)\) both exist and are equal. When that common value also equals \(f(a)\), the function is continuous at \(a\). For a piecewise formula, the limit from the left uses the piece valid for \(x < a\) and the limit from the right uses the piece valid for \(x > a\).

## Proof

A two-sided limit exists when the values approach one number \(L\) from both directions. If the limit exists, restricting \(x\) to \(x < a\) or to \(x > a\) still forces the values toward \(L\), so both one-sided limits exist and equal \(L\). Conversely, if both one-sided limits equal \(L\), then for \(\varepsilon > 0\) there is a left threshold and a right threshold; the smaller of the two distances gives \(|f(x) - L| < \varepsilon\) for all \(x\) within it, which is the two-sided definition.

## Worked example

Find the constant \(a\) that makes
\[
f(x) = \begin{cases} x^{2} + 1, & x < 1, \\ ax + 3, & x \ge 1 \end{cases}
\]
continuous at \(1\). From the left, \(x^{2} + 1 \to 2\). From the right, \(ax + 3 \to a + 3\). Continuity requires both to equal \(f(1) = a + 3\), so \(a + 3 = 2\), hence \(a = -1\).

**Answer.** \(a = -1\).

**Check.** With \(a = -1\), \(f(0.99) = 1.9801\) and \(f(1.01) = 1.99\), both close to \(f(1) = 2\).

### Common mistake

Matching the two formulas at the breakpoint is not enough; the common value must also equal the assigned value \(f(a)\). A piecewise function can have equal one-sided limits and still fail to be continuous at \(a\) when \(f(a)\) is defined differently or left undefined.
