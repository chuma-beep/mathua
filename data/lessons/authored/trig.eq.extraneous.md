# Extraneous solutions in trigonometric equations

Squaring both sides of a trigonometric equation is irreversible, so it can produce candidates that solve the squared equation and not the original.

## Where squaring adds roots

Squaring removes the sign of both sides. That removed sign is what creates the extra roots. Take
\(\sin x + \cos x = 1\). Squaring gives \(1 + 2\sin x\cos x = 1\), so \(\sin x\cos x = 0\) and the
candidates are 0, 90, 180 and 270 degrees. The original holds at 0 and 90 degrees and fails at the
other two, where the sum is -1 instead of 1.

## Testing each candidate

The test is substitution into the equation as written, before any transformation. At 180 degrees,
\(\sin x + \cos x\) is \(0 - 1 = -1\), so the candidate is rejected. At 270 degrees it is
\(-1 + 0 = -1\), also rejected. A useful shortcut is to note the sign of each side before
squaring: the right side is positive, so a candidate making the left side negative cannot work.

## Reporting the valid set

The same discipline applies to every squared equation. The valid set is often smaller than the
candidate list. For \(\cos x - \sin x = 1\), squaring gives \(1 - 2\sin x\cos x = 1\), the same
four candidates. Substitution keeps only 0 and 270 degrees, so this equation has two solutions in
a turn rather than four.

State the valid set alone and say that the rejected values came from squaring.

## Theorem (Extraneous solutions from non-equivalent steps)

A step that is not an equivalence, such as squaring or multiplying by an expression that can vanish, can introduce solutions of the transformed equation that do not solve the original. Every candidate must be checked in the original equation.

## Proof

Squaring is implication in one direction only: $x = y$ implies $x^2 = y^2$, but the converse fails when $x = -y \ne 0$. Similarly multiplying by $g(\theta)$ is valid only where $g \ne 0$, and points with $g = 0$ may satisfy the multiplied equation without satisfying the original. Hence the transformed solution set contains the original one, and the difference consists exactly of the introduced points.

## Worked example

Solve $\sqrt{2}\sin\theta = \cos\theta$ by squaring and check.

**Step 1.** Squaring: $2\sin^2\theta = \cos^2\theta$, so $3\sin^2\theta = 1$ and $\sin\theta = \pm1/\sqrt3$.

**Step 2.** Candidates include angles in all four quadrants.

**Step 3.** Checking signs in the original leaves only those where sine and cosine share a sign, that is quadrants I and III.

**Answer.** Half of the squared-equation candidates are extraneous, and the admissible ones satisfy the original.

**Check.** At $\theta = \arcsin(1/\sqrt3) \approx 0.615$ both sides are about $0.816$, while at $\pi - 0.615$ the signs differ and the original fails.

### Counterexample

Squaring is the classic source of extraneous roots, and the check is not optional. The equation $\sin\theta = -1/2$ squared gives $\sin^2\theta = 1/4$, solved by both $7\pi/6$ and $\pi/6$; the latter has sine $+1/2$ and does not solve the original. Reporting both doubles the answer, and only substitution distinguishes them.
