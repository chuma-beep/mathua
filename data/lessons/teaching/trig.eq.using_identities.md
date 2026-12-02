# Solving Equations with Identities

## Replace Before Solving

Use a Pythagorean, sum or double-angle identity to rewrite the equation in a single trigonometric function.

For an equation containing sine squared and cosine, replace cosine squared by one minus sine squared, or the other way round.

Choose the replacement that leaves the simplest equation; both directions are valid but one may factor more easily.

## Factoring and Solving

After substitution, factor the equation or treat it as a quadratic in the remaining function.

If the equation becomes 2u squared minus u minus one equals zero, factor it and solve for u before returning to the angle.

Reject any value outside the range of sine or cosine, since those functions never take such values.

## Checking in the Original

A solution produced through an identity must satisfy the original equation, not only the rewritten one.

Squaring both sides can introduce extraneous solutions, so substitution is not optional in those cases.

List the solutions in the requested interval and state the period if the equation is not restricted.

## Theorem (Reduction by identity)

An equation mixing different trigonometric functions is solved by rewriting everything in one function through the Pythagorean and double-angle identities, provided the rewriting is an equivalence on the domain considered.

## Proof

Substituting an identity replaces an expression by an equal one wherever the identity holds, so the solution set is preserved on that domain. The resulting single-function equation is solved by the standard methods. If the identity has restricted validity, such as the half-angle tangent form at $\pi$, the excluded points must be handled separately.

## Worked example

Solve $2\sin^2\theta = 3\cos\theta$ for $\theta \in [0, 2\pi)$.

**Step 1.** Replace $\sin^2\theta$ by $1 - \cos^2\theta$: $2 - 2\cos^2\theta = 3\cos\theta$.

**Step 2.** Rearrange: $2\cos^2\theta + 3\cos\theta - 2 = 0$, with roots $\cos\theta = 1/2$ and $\cos\theta = -2$.

**Step 3.** Only $1/2$ is admissible, giving $\theta = \pi/3$ and $5\pi/3$.

**Answer.** $\theta \in \{\pi/3, 5\pi/3\}$.

**Check.** At $\pi/3$ the left side is $2(3/4) = 3/2$ and the right is $3/2$, both equal.

### Counterexample

Rewriting through an identity can enlarge the domain and admit false solutions. Squaring an equation is the standard trap: from $\sin\theta = \cos\theta$ squaring gives $\sin^2\theta = \cos^2\theta$, whose solutions include $\theta = 3\pi/4$, where the original sides have opposite signs. An equivalence-preserving rewrite never does this; squaring is not such a rewrite.
