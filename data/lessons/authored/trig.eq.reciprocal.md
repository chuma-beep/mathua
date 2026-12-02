# Equations with reciprocal trigonometric functions

A reciprocal trigonometric equation contains secant, cosecant or cotangent, so rewriting those ratios as cosine, sine and tangent reduces it to an equation in the three basic functions.

## Rewriting in sine and cosine

Each reciprocal has a direct definition to substitute. The equation \(\sec x = 2\) becomes
\(\cos x = 1/2\), whose solutions in one turn are 60 and 300 degrees. Likewise \(\csc x = -2\)
becomes \(\sin x = -1/2\), giving 210 and 330 degrees. Cotangent is the quotient
\(\cos x/\sin x\), so a cotangent equation is really a ratio of two basic functions.

## Clearing denominators

Cleared of fractions, a reciprocal equation often becomes a polynomial in one ratio. The equation
\(\csc^{2}x = 4\) gives \(\sin^{2}x = 1/4\), so \(\sin x = 1/2\) or \(\sin x = -1/2\). The four
angles 30, 150, 210 and 330 degrees all satisfy it. Clearing is safe only after recording that no
denominator can ever vanish.

## Rejecting undefined values

A value that makes a denominator zero is not a solution, however well it fits the cleared
equation. The equation \(\sec x = 0\) has no solution at all, because \(1/\cos x\) is never zero.
In \(\tan x + \cot x = 2\), multiplying by \(\tan x\) leaves a quadratic in \(\tan x\) whose only
root is 1. The angles are then 45 and 225 degrees. Neither makes a denominator vanish in the
original equation.

Record the excluded angles beside the solution set itself.

## Theorem (Equations in reciprocal functions)

An equation in $\sec$, $\csc$ or $\cot$ is converted to one in $\cos$, $\sin$ or $\tan$ by the reciprocal identities, with the proviso that the reciprocal's denominator must not vanish. Solutions must be checked against the original domain.

## Proof

Each reciprocal function is defined by a quotient of the basic functions, so substituting turns the equation into a rational equation in sine and cosine. Multiplying through by the denominator is valid only where it is nonzero, and any resulting solution making it zero is extraneous. The remaining solutions are exactly those of the original.

## Worked example

Solve $\sec\theta = 2$ for $\theta \in [0, 2\pi)$.

**Step 1.** Convert: $\cos\theta = 1/2$.

**Step 2.** The solutions are $\pi/3$ and $5\pi/3$.

**Step 3.** Neither makes the cosine zero, so both are admissible.

**Answer.** $\theta \in \{\pi/3, 5\pi/3\}$.

**Check.** $\sec(\pi/3) = 2$ and $\sec(5\pi/3) = 2$, and both points are in the interval.

### Counterexample

Clearing denominators can introduce solutions where the original is undefined. Solving $\cot\theta = 0$ by writing $\cos\theta = 0$ gives $\theta = \pi/2$ and $3\pi/2$, which are indeed solutions; but solving $\csc\theta = \sin\theta$ by multiplying by $\sin\theta$ gives $\sin^2\theta = 1$, whose solutions include $\theta = \pi/2$, where $\csc$ is defined, and also points where the multiplication was invalid unless checked. Domain checking is the safeguard.
