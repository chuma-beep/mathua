# Combining sine and cosine into one wave

A sine wave plus a cosine wave of the same frequency is another sine wave. The amplitude is the hypotenuse of the coefficient triangle and the phase shift records their ratio.

## The amplitude

For a sine x plus b cosine x, the amplitude R satisfies R squared equals a squared plus b squared. A Pythagorean triple keeps R an integer. The amplitude is the hypotenuse of the triangle with legs a and b.

## The phase relation

The expanded form R sine of x plus phi has sine coefficient R cosine phi and cosine coefficient R sine phi. Thus R cosine phi equals a. The phase is determined by the two coefficients.

## Evaluating the combined wave

At x equal to zero, sine is zero and cosine is one, so the value is b. Evaluating at other exact angles gives further integer checks. The combined wave is useful for adding oscillations with the same frequency.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context.

## Theorem (Combining a sine and cosine of the same frequency)

$a\sin\omega t + b\cos\omega t = R\sin(\omega t + \phi)$ with $R = \sqrt{a^2+b^2}$ and $\tan\phi = b/a$ adjusted for the quadrant. The amplitude is $R$ and the phase is $\phi$.

## Proof

Expand $R\sin(\omega t + \phi) = R\cos\phi\sin\omega t + R\sin\phi\cos\omega t$ and match coefficients: $R\cos\phi = a$ and $R\sin\phi = b$. Squaring and adding gives $R^2 = a^2+b^2$, and the ratio gives the tangent of the phase. The quadrant is fixed by the signs of $a$ and $b$.

## Worked example

Write $5\sin(2t) - 12\cos(2t)$ in amplitude-phase form.

**Step 1.** $R = \sqrt{25 + 144} = 13$.

**Step 2.** $\cos\phi = 5/13$ and $\sin\phi = -12/13$, so $\phi \approx -67.38^\circ$.

**Step 3.** The form is $13\sin(2t - 1.176)$.

**Answer.** $13\sin(2t - 1.176)$.

**Check.** At $t = 0$ the expression is $-12$, and $13\sin(-1.176) \approx -12$, matching.

### Counterexample

Taking $\phi = \arctan(b/a)$ without the quadrant gives the wrong phase when $a < 0$. For $-\sin t - \cos t$ the ratio is $1$, suggesting $\phi = \pi/4$, but the correct phase is $5\pi/4$, giving a negative amplitude if the principal value is used. The quadrant of $(a,b)$ is essential, not optional.
