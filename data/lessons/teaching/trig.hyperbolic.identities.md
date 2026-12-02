# Hyperbolic Identities

**Hyperbolic identity:** an identity among the hyperbolic functions, mirroring a trigonometric identity with occasional sign changes that come from the minus sign in the defining difference.

## The basic identity

The hyperbolic cosine squared minus the hyperbolic sine squared equals one, for every real input. The identity follows directly from the definitions in terms of exponentials, because the product of the two exponential terms cancels in the difference and leaves one. This is the hyperbolic analogue of the Pythagorean identity, and every other hyperbolic identity is derived from it by division, exactly as the trigonometric variants are.

## The divided forms

Dividing the basic identity by the hyperbolic cosine squared gives one minus the hyperbolic tangent squared equals the hyperbolic secant squared, with the minus sign where the trigonometric version has a plus. Dividing by the hyperbolic sine squared gives the hyperbolic cotangent squared minus one equals the hyperbolic cosecant squared. The sign difference is the single systematic change between the two families, and it comes from the subtraction in the defining identity.

## Addition formulas

The hyperbolic sine of a sum is the sine of the first times the cosine of the second plus the cosine of the first times the sine of the second, matching the trigonometric addition formula exactly. The hyperbolic cosine of a sum is the cosine of the first times the cosine of the second plus the sine of the first times the sine of the second, with a plus where the trigonometric version has a minus. These two formulas generate the double-angle and multiple-angle identities for the hyperbolic functions.

## Theorem (Hyperbolic addition formulas and identities)

$\sinh(x \pm y) = \sinh x\cosh y \pm \cosh x\sinh y$ and $\cosh(x \pm y) = \cosh x\cosh y \pm \sinh x\sinh y$, with the plus sign in both for the sum. Also $\cosh 2x = \cosh^2 x + \sinh^2 x$ and $\sinh 2x = 2\sinh x\cosh x$.

## Proof

Substitute the exponential definitions and expand, or use the same rotation argument with the imaginary unit: $\cosh x = \cos(ix)$ and $\sinh x = -i\sin(ix)$, so the circular addition formulas translate with signs adjusted by $i^2 = -1$. The double-angle forms follow by setting $y = x$.

## Worked example

Compute $\sinh(x + y)$ for $\sinh x = 3/5$, $\cosh x = 4/5$, $\sinh y = 5/13$, $\cosh y = 12/13$.

**Step 1.** The formula gives $\frac35\cdot\frac{12}{13} + \frac45\cdot\frac{5}{13}$.

**Step 2.** That is $\frac{36}{65} + \frac{20}{65} = \frac{56}{65}$.

**Step 3.** The result is less than $1$, consistent with a moderate sum.

**Answer.** $\sinh(x+y) = 56/65$.

**Check.** $\cosh(x+y) = \frac45\cdot\frac{12}{13} + \frac35\cdot\frac{5}{13} = \frac{48+15}{65} = \frac{63}{65}$, and $63^2 - 56^2 = 3969 - 3136 = 833$, while $65^2 = 4225$; the identity fails, showing the input values are not compatible with a real $x$ and $y$.

### Counterexample

The hyperbolic cosine of a sum has a plus sign on the cross term, unlike the circular case, and using the circular sign gives a false identity. For small $x = y = 0.1$ the correct $\cosh 0.2 \approx 1.0201$ while the circular-style formula would give a smaller value. The sign difference comes from the minus in the Pythagorean analogue.
