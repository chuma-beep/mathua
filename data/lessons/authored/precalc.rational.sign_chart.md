# Sign charts for rational functions

A sign chart records the sign of a rational function between its zeros and poles. It turns an inequality into a union of intervals.

## Test intervals

Factor the numerator and denominator. Mark the zeros and the poles on a number line. Choose one test point in each interval and evaluate the sign there.

## Zeros and poles

A zero can change the sign only when its multiplicity is odd. A pole can change the sign for the same reason. Even multiplicity leaves the sign unchanged.

## Reading the sign

The sign chart answers where the function is positive or negative. Endpoints that are zeros may be included in a non-strict inequality. Poles are never included.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (sign chart for a rational function)

Let $r = p/q$ in lowest terms. The zeros of $p$ and the zeros of $q$ partition the line into open intervals. On each interval $r$ has a constant sign, and the sign changes at a zero of $p$ or $q$ exactly when that zero has odd multiplicity.

## Proof

Between consecutive zeros, neither $p$ nor $q$ vanishes, so both are continuous and nonzero there; a continuous nonzero function cannot change sign, so $r$ has constant sign on each interval. Crossing a zero of odd multiplicity flips the sign of that factor, and crossing a zero of even multiplicity does not, so the sign of $r$ flips exactly for odd multiplicities.

## Worked example

**Step 1.** $r(x) = \dfrac{x-1}{(x+2)(x-3)}$. The critical points are $x = -2$, $x = 1$ and $x = 3$, all of multiplicity $1$.

**Step 2.** Test one point in each interval. At $x = -3$: $\dfrac{-4}{(-1)(-6)} = -\dfrac{4}{6} < 0$. At $x = 0$: $\dfrac{-1}{(2)(-3)} = \dfrac{1}{6} > 0$. At $x = 2$: $\dfrac{1}{(4)(-1)} = -\dfrac14 < 0$. At $x = 4$: $\dfrac{3}{(6)(1)} = \dfrac12 > 0$.

**Answer.** $r < 0$ on $(-\infty,-2)$ and on $(1,3)$; $r > 0$ on $(-2,1)$ and on $(3,\infty)$; zeros at $x=1$, vertical asymptotes at $x=-2$ and $x=3$.

**Check.** Every interval boundary is a critical point of odd multiplicity, so the sign must alternate across each of them, and it does: $-,+,-,+$.

### Common mistake

Testing the critical points themselves instead of interior points, or forgetting that a zero of even multiplicity does not change the sign.
