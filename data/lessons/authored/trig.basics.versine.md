# Versine and coversine

The versine and coversine measure how far sine and cosine fall short of one. They turn small-angle and haversine calculations into integer arithmetic on a right triangle.

## The versine and coversine definitions

The versine of an angle is 1 minus its cosine. The coversine is 1 minus its sine. Both are zero at the angle where the corresponding function equals one and reach their largest values at the opposite extreme.

## Exact values from a right triangle

A 3-4-5 triangle supplies exact sine and cosine values. If the cosine is 3/5, the versine is 2/5; if the sine is 4/5, the coversine is 1/5. Multiplying by the denominator clears the fraction and gives an integer.

## Adding the two functions

The sum of versine and coversine is 2 minus the sum of sine and cosine. With a common denominator this becomes an integer calculation. This combination appears in identities that compare a function with its complement.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context.

## Theorem (Half-angle form of the versine)

$\operatorname{vers}\theta = 1 - \cos\theta = 2\sin^2(\theta/2)$, so the versine is nonnegative, vanishes exactly at multiples of $2\pi$, and equals $2$ at odd multiples of $\pi$.

## Proof

The half-angle identity $\sin^2(\theta/2) = (1 - \cos\theta)/2$ rearranges to the claim. The sine squared is nonnegative and vanishes exactly when $\theta/2$ is a multiple of $\pi$, that is $\theta$ a multiple of $2\pi$; it reaches $1$ when $\theta/2$ is an odd multiple of $\pi/2$, giving the versine value $2$.

## Worked example

Evaluate the versine at $\theta = \pi/2$ and $\pi$.

**Step 1.** $\cos(\pi/2) = 0$, so the versine is $1$.

**Step 2.** $\cos\pi = -1$, so the versine is $2$.

**Step 3.** The half-angle form gives $2\sin^2(\pi/4) = 2\cdot\frac12 = 1$ and $2\sin^2(\pi/2) = 2$.

**Answer.** The values are $1$ and $2$.

**Check.** Both agree with the half-angle formula, and the second is the maximum value, as the range $[0,2]$ predicts.

### Counterexample

The versine is not the same as the coversine, and the two measure complementary offsets. The coversine is $1 - \sin\theta$, which vanishes at $\pi/2$ rather than at $0$. In the haversine formula for great-circle distance, $1 - \cos\theta$ appears halved, and substituting $1 - \sin\theta$ would measure the wrong angle entirely.
