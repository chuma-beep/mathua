# Solving trigonometric equations by factoring

Factoring turns a trigonometric equation into a product of ratios whose zeros are read off one factor at a time.

## The zero-product step

A product is zero only when one of its factors is zero. Write \(2\sin x\cos x - \sin x = 0\) as
\(\sin x(2\cos x - 1) = 0\). Then either \(\sin x = 0\) or \(\cos x = 1/2\). The first gives 0 and
180 degrees, the second gives 60 and 300 degrees. It has four solutions in one turn.

## Removing common factors

Dividing through by a common factor destroys the solutions that factor carries. The equation
\(\sin x\tan x = \sin x\) loses both of its roots at 0 and 180 degrees if both sides are divided
by \(\sin x\). Collecting instead gives \(\sin x(\tan x - 1) = 0\). Now \(\sin x = 0\) at 0 and
180 degrees, while \(\tan x = 1\) at 45 and 225 degrees. The answer is four angles rather than
two.

## Checking every branch

Each factor carries its own count. One branch can contribute nothing at all. In
\(\cos x(2\sin x + 3) = 0\) the second factor would need \(\sin x = -3/2\), which no angle
satisfies, because the sine of an angle never leaves the interval from -1 to 1. Only
\(\cos x = 0\) survives, at 90 and 270 degrees. A product that looks like two branches yields two
solutions.

A branch with an impossible ratio is rejected before any angle is written down.

## Theorem (Solving by factoring)

If an equation can be written as a product of trigonometric factors equal to zero, the solution set is the union of the solution sets of the factors. No factor may be cancelled against another expression.

## Proof

A product is zero exactly when one factor is zero, over the real numbers. Each factor is an equation of the types already solved, and the union of their solution sets is the full solution set of the product equation. Cancelling a factor divides by an expression that may vanish, which removes exactly those solutions from the set.

## Worked example

Solve $\tan\theta\sin\theta = \tan\theta$.

**Step 1.** Bring all terms to one side: $\tan\theta(\sin\theta - 1) = 0$.

**Step 2.** $\tan\theta = 0$ gives $\theta = k\pi$; $\sin\theta = 1$ gives $\theta = \pi/2 + 2k\pi$.

**Step 3.** Both families satisfy the original.

**Answer.** $\theta \in \{k\pi\} \cup \{\pi/2 + 2k\pi\}$.

**Check.** At $\theta = \pi/2$ both sides are undefined for tangent in the naive form, so the original equation is understood where $\tan\theta$ exists; the factored form shows the solution came from the vanishing factor, and the domain check confirms which points are admissible.

### Counterexample

Cancelling removes solutions, and the loss is invisible afterwards. Dividing $\sin\theta\cos\theta = \cos\theta$ by $\cos\theta$ gives $\sin\theta = 1$, discarding $\theta = \pi/2$ and $3\pi/2$ where the cosine is zero and the original holds. Factoring preserves those roots, and cancellation is only valid where the divisor is known to be nonzero.
