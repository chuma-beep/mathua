# Sum-to-Product Formulas

**Sum-to-product:** identities that rewrite a sum or difference of two sines or cosines as a product, the inverse direction of the product-to-sum formulas.

## The four sums

A sum of two sines is twice the sine of the average angle times the cosine of the half difference. A difference of two sines is twice the cosine of the average times the sine of the half difference. A sum of two cosines is twice the cosine of the average times the cosine of the half difference, and a difference of two cosines is minus twice the sine of the average times the sine of the half difference. Every one of them uses the average and the half difference of the two angles.

## Deriving them

Each identity follows from the product-to-sum formulas by substituting the average and half difference for the two angles and solving for the sum. Writing the two angles as the average plus the half difference and the average minus the half difference turns their sum into twice the average and their difference into the difference itself. Adding or subtracting the product-to-sum pair then leaves the sum or difference on one side, which is the identity.

## Uses

Sums of sines and cosines are what an interference pattern actually produces, so the sum-to-product direction is the one that reveals the envelope. Two tones of nearly equal frequency sum to a single tone at the average frequency whose amplitude varies at the half difference, which is the beat. In equations, a sum equal to zero becomes a product equal to zero, which splits into the separate cases that the zero-product rule can solve.

## Theorem (Sum-to-product formulas)

$\sin A + \sin B = 2\sin\frac{A+B}{2}\cos\frac{A-B}{2}$ and $\cos A + \cos B = 2\cos\frac{A+B}{2}\cos\frac{A-B}{2}$, with differences giving the corresponding sine terms.

## Proof

Write $A = \frac{A+B}{2} + \frac{A-B}{2}$ and $B = \frac{A+B}{2} - \frac{A-B}{2}$, then apply the addition formulas. The sine terms add with the cross terms doubling and the cosine terms add with the product terms doubling, yielding the stated identities. The difference forms follow by subtracting instead.

## Worked example

Factor $\sin 70^\circ + \sin 10^\circ$.

**Step 1.** The half-sum is $40^\circ$ and the half-difference is $30^\circ$.

**Step 2.** The sum is $2\sin 40^\circ\cos 30^\circ$.

**Step 3.** Numerically $2(0.643)(0.866) \approx 1.113$.

**Answer.** The sum equals $2\sin 40^\circ\cos 30^\circ = \sqrt3\sin 40^\circ$.

**Check.** Directly, $\sin 70^\circ \approx 0.940$ and $\sin 10^\circ \approx 0.174$, summing to $1.114$, consistent.

### Counterexample

Sum-to-product requires the two terms to have the same frequency, and applying it across different frequencies is invalid. $\sin x + \sin 2x$ does not factor by the formula with $A = x$, $B = 2x$ into a single product of the same kind, because the derivation assumes equal amplitudes of the same frequency. The identity is a factorisation tool for a specific shape, not a general algebraic rule.
