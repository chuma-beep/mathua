# Variants of the Pythagorean Identity

**Pythagorean variants:** the three identities that relate each trigonometric function to its cofunction pair, obtained by dividing the basic identity by a square.

## The three forms

Dividing the basic identity that the sine square plus the cosine square is one by the cosine square gives the tangent square plus one equals the secant square. Dividing by the sine square gives one plus the cotangent square equals the cosecant square. Subtracting the tangent square from both sides of the first gives the secant square minus the tangent square equals one, which is the same identity rearranged for use in the other direction.

## Choosing a form

The form to use is the one whose functions already appear in the expression being simplified. An expression with secants and tangents is reduced with the secant identity, one with cosecants and cotangents with the cosecant identity, and one with a mixture of sines and cosines with the basic identity. Each variant is an exact identity wherever both sides are defined, so a substitution never changes the value, only the appearance.

## Domain caveats

The variants inherit the restrictions of the functions they contain. The secant and tangent forms exclude the angles where the cosine is zero, and the cosecant and cotangent forms exclude the angles where the sine is zero, so an identity proved by division holds only where the divisor is nonzero. This is why a simplification can appear to hold at an excluded angle and must be checked separately there, which is the same care an algebraic cancellation of a factor requires.

## Theorem (Variants for tangent, secant, cotangent and cosecant)

Dividing the Pythagorean identity gives $1 + \tan^2\theta = \sec^2\theta$ and $1 + \cot^2\theta = \csc^2\theta$, wherever the functions are defined. These are the only independent quadratic relations among the six functions.

## Proof

Dividing $\sin^2 + \cos^2 = 1$ by $\cos^2$ gives $1 + \tan^2 = \sec^2$ where $\cos \ne 0$, and dividing by $\sin^2$ gives the cotangent form where $\sin \ne 0$. Any quadratic relation among the six reduces to one of these after replacing reciprocal and ratio functions by sine and cosine, so no others are independent.

## Worked example

Given $\sec\theta = 5/3$ with $\theta$ in quadrant I, find $\tan\theta$.

**Step 1.** $\tan^2\theta = \sec^2\theta - 1 = 25/9 - 1 = 16/9$.

**Step 2.** So $\tan\theta = \pm4/3$.

**Step 3.** Quadrant I gives the positive sign.

**Answer.** $\tan\theta = 4/3$.

**Check.** $\cos\theta = 3/5$ and $\sin\theta = 4/5$, so the tangent is $4/3$, consistent.

### Counterexample

The tangent variant does not hold where the cosine vanishes, and applying it at $\pi/2$ produces an undefined secant. There $\tan$ and $\sec$ both fail to exist, so the equation is meaningless rather than true or false. Domain restrictions travel with an identity, and ignoring them turns a true statement into an error at the excluded points.
