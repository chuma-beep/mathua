# Solving Multiple-Angle Equations

## The Double-Angle Form

An equation such as sin(2x) = 0 is solved by first treating 2x as a single angle. The general solution for that angle is then divided by two.

Every solution of the inner equation contributes a solution of the original equation, and the division may bring new solutions into the requested interval.

Keep the period of the inner angle in mind: sin(2x) repeats twice as fast as sin(x).

## Working Within an Interval

When the answer must lie between 0 and 360 degrees, list the inner-angle solutions in the wider range and then halve each one.

For sin(2x) = 0, the inner solutions are 0, 180, 360 and 540 degrees, giving 0, 90, 180 and 270 degrees after halving.

Discard any value outside the interval and order the rest from smallest to largest.

## Checking Solutions

Substitute each candidate into the original equation. A solution of the doubled equation is valid only if the original also holds.

Graph both sides on the same axes to see the intersections; the number of intersections in one period is a quick check.

If a solution is lost, check whether division by two missed a family of inner solutions.

## Theorem (Equations with a multiple angle)

The equation $f(n\theta) = c$ is solved by first solving $f(\phi) = c$ for $\phi$, then setting $n\theta = \phi$ and dividing, adjusting the period to $\frac{2\pi}{n}$ or $\frac{\pi}{n}$.

## Proof

The substitution $\phi = n\theta$ maps solutions of the multiple-angle equation bijectively onto solutions of the basic equation, and every solution of the basic equation yields one of $\theta$ after division. Because $\theta$ ranges over a full turn while $n\theta$ ranges over $n$ turns, the periodic step in $\theta$ is the original step divided by $n$, and all solutions in a fundamental interval are captured by taking enough values of $k$.

## Worked example

Solve $\cos 3\theta = 0$ for $\theta \in [0, 2\pi)$.

**Step 1.** $3\theta = \pi/2 + k\pi$.

**Step 2.** $\theta = \pi/6 + k\pi/3$.

**Step 3.** For $k = 0, \ldots, 5$ the values lie in $[0, 2\pi)$, giving six solutions.

**Answer.** $\theta \in \{\pi/6, \pi/2, 5\pi/6, 7\pi/6, 3\pi/2, 11\pi/6\}$.

**Check.** Each gives $3\theta$ an odd multiple of $\pi/2$, where the cosine vanishes, and there are exactly $2\cdot3 = 6$ in a full turn, as the period $\pi/3$ over $2\pi$ predicts.

### Counterexample

Dividing the period without increasing the count of solutions loses roots. For $\cos 3\theta = 0$ on $[0,2\pi)$ there are six solutions, and writing only $\theta = \pi/6$ and $\theta = \pi/6 + \pi$ misses four of them. The number of solutions in a fundamental interval equals the original count times $n$, and the bookkeeping must reflect it.
