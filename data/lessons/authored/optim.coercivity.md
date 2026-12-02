# Coercivity and existence

A function is coercive when it tends to infinity as its argument leaves every bounded region. Coercivity plus continuity guarantees that a minimum exists, because a minimizing sequence cannot escape to infinity. Without it, an infimum can be approached but never attained, and a solver can run forever toward a value it will not reach.

## Testing coercivity

For a quadratic with matrix, coercivity is positive definiteness, since the quadratic term dominates the linear term in every direction. For a polynomial in one variable, the leading degree must be even and its coefficient positive. A function that is constant along a direction, such as a linear function, is not coercive, because it does not grow in that direction.

## Deciding existence

Continuity and coercivity together imply that a global minimizer exists. Continuity alone gives an infimum. On a closed bounded feasible set, continuity alone is enough, because the set is compact. Existence is therefore a statement about the interaction between the function and the set, and each hypothesis covers a different way a minimizing sequence could fail to converge.

## Bounding a minimizing sequence

Coercivity gives an explicit radius beyond which the function exceeds any chosen level. If a point with value below that level is known, the minimizer must lie inside the corresponding ball. That bound turns an infinite search into a bounded one, and it is the first step in many global methods. The bound is computable from the growth rate, not merely existential.

Existence is the hypothesis behind writing the minimum rather than the infimum. Coercivity is the usual way to obtain it on an unbounded domain, and it also supplies the radius that makes a search finite.

## Worked example

Decide whether \(f(x)=e^x\) and \(g(x)=x^4-x^2\) attain their minima on the real line.

**Step 1. Check \(f\).** As \(x\to-\infty\), \(e^x\to 0\), so \(f\) does not tend to infinity in every direction. It is not coercive, and indeed \(f(x)>0\) with no point giving \(0\).

**Step 2. Check \(g\).** As \(|x|\to\infty\), \(x^4\) dominates \(x^2\), so \(g(x)\to\infty\) in both directions.

**Step 3. Solve \(g\).** \(g'(x)=4x^3-2x=2x(2x^2-1)\), so the stationary points are \(0\) and \(\pm 1/\sqrt2\). Evaluating, \(g(0)=0\) and \(g(\pm 1/\sqrt2)=\tfrac14-\tfrac12=-\tfrac14\).

**Answer.** \(f\) has no minimiser and \(g\) has two global minimisers at \(x=\pm 1/\sqrt2\) with value \(-1/4\).

**Check.** \(g(2)=16-4=12\) and \(g(1)=0\), so the value at the stationary points is indeed the lowest.

## Theorem

A continuous coercive function on a closed set attains its minimum. The proof takes a sublevel set, which is bounded by coercivity and closed by continuity, and applies the extreme value theorem on that compact set.

### Common mistake

Assuming a bounded function attains its minimum. \(e^x\) is bounded below on the line, and its infimum is approached and never reached, which is exactly what coercivity rules out.
