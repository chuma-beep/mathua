# Linear Trigonometric Equations

**Linear trigonometric equation:** an equation in which a trigonometric function appears only to the first power, solved by isolating the function and then reading the angles.

## Isolate the function

A linear trigonometric equation has the shape of a constant times a function equal to a constant, possibly with further terms that are also linear in the same function. The first move is always algebraic: collect the terms in the function and divide, exactly as a linear equation in a variable is solved. The result is a statement that the function equals a number, and only then does trigonometry begin.

## Read the angles

If the isolated value is outside the range of the function, the equation has no solution, which is the first thing to check. If it is inside, the reference angle comes from the special angles or from an inverse function, and the quadrants come from the sign. The sine is positive in the first and second quadrants and negative in the third and fourth, the cosine is positive in the first and fourth, and the tangent is positive in the first and third. The smallest nonnegative solution is the base angle in the lowest quadrant that matches the sign.

## Worked reading

An equation that twice the sine equals one isolates a sine of one half, whose smallest nonnegative solution is thirty degrees. An equation that twice the sine equals minus one isolates a sine of minus one half, whose smallest nonnegative solution is two hundred ten degrees, in the third quadrant. An equation that twice the sine equals two isolates a sine of one, giving ninety degrees, and one that isolates a sine of zero gives zero. Each case is decided by the sign and by the range.

## Theorem (Linear equations in sine and cosine)

An equation $a\sin\theta + b\cos\theta = c$ has solutions exactly when $c^2 \le a^2 + b^2$, and then reduces to $\sqrt{a^2+b^2}\sin(\theta + \phi) = c$ with $\tan\phi = b/a$, adjusted for quadrant.

## Proof

Write $a\sin\theta + b\cos\theta = R\sin(\theta + \phi)$ with $R = \sqrt{a^2+b^2}$ by expanding the right side and matching coefficients, which gives $R\cos\phi = a$ and $R\sin\phi = b$. A sine takes values in $[-R,R]$, so a solution exists exactly when $|c| \le R$. The reduced equation is basic and is solved by the usual general solution.

## Worked example

Solve $3\sin\theta + 4\cos\theta = 5$.

**Step 1.** $R = \sqrt{9+16} = 5$, so the equation reads $5\sin(\theta+\phi) = 5$ with $\cos\phi = 3/5$, $\sin\phi = 4/5$.

**Step 2.** Then $\sin(\theta+\phi) = 1$, so $\theta + \phi = \pi/2 + 2k\pi$.

**Step 3.** With $\phi = \arcsin(4/5) \approx 0.927$, $\theta \approx 0.643 + 2k\pi$.

**Answer.** $\theta = \pi/2 - \phi + 2k\pi \approx 0.643 + 2k\pi$.

**Check.** At $\theta = 0.643$: $3(0.6) + 4(0.8) = 1.8 + 3.2 = 5$, confirming the value.

### Counterexample

When $|c| > R$ there is no solution, and the algebra still produces a formal answer if the range is ignored. For $3\sin\theta + 4\cos\theta = 6$ the reduced equation reads $\sin(\theta+\phi) = 6/5$, which no angle satisfies. Applying an inverse to $6/5$ returns an undefined value, and treating it as an angle invents a solution.
