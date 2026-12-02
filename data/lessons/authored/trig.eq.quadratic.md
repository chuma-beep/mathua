# Quadratic equations in a trigonometric function

## A quadratic in disguise

An equation like \(2\sin^{2}x + \sin x - 1 = 0\) has three terms, one of which is the square of
another. Reading \(\sin x\) as a single unknown makes that visible: with \(u = \sin x\) the equation
is \(2u^{2} + u - 1 = 0\), an ordinary quadratic.

Nothing about the trigonometry has to happen before the factoring. The substitution is bookkeeping
that keeps the shape in view.

## Factoring and the roots

\(2u^{2} + u - 1\) factors as \((2u - 1)(u + 1)\), so the quadratic is solved by \(u = 1/2\) or
\(u = -1\). Substituting back gives \(\sin x = 1/2\) or \(\sin x = -1\), and the equation is now two
first-degree equations in a ratio.

A root outside \([-1, 1]\) would be discarded here rather than solved, because no angle has such a
sine. That is the one place where a quadratic in a ratio differs from a quadratic in a number.

## Counting the angles in one turn

Each surviving root contributes the angles in the first turn whose sine is that value. A sine of
\(1/2\) is reached twice, at \(30^{\circ}\) and at \(150^{\circ}\); a sine of \(-1\) is reached once,
at \(270^{\circ}\), because the turning points of the wave are the values a horizontal line touches
only at a peak.

So \(2\sin^{2}x + \sin x - 1 = 0\) has three solutions between \(0^{\circ}\) and \(360^{\circ}\). The
count follows from the roots and from which of them the sine reaches at a turning point.

## Theorem (Quadratic equations in one trigonometric function)

An equation of the form $a f(\theta)^2 + b f(\theta) + c = 0$ in a single trigonometric function is solved by substituting $u = f(\theta)$, solving the quadratic, and retaining only roots in the range of $f$; each retained root then gives a basic equation.

## Proof

The substitution is a bijection between solutions of the trigonometric equation and roots of the quadratic that lie in the range of $f$. The quadratic has at most two roots, and each admissible root produces the solution family of a basic equation. Roots outside the range, such as $|\sin\theta| > 1$, correspond to no angle and are discarded.

## Worked example

Solve $2\sin^2\theta - \sin\theta - 1 = 0$.

**Step 1.** Let $u = \sin\theta$: $2u^2 - u - 1 = (2u + 1)(u - 1) = 0$.

**Step 2.** The roots are $u = -1/2$ and $u = 1$, both in $[-1,1]$.

**Step 3.** $\sin\theta = -1/2$ gives $\theta = 7\pi/6 + 2k\pi$ or $11\pi/6 + 2k\pi$, and $\sin\theta = 1$ gives $\theta = \pi/2 + 2k\pi$.

**Answer.** The solutions are $\{\pi/2 + 2k\pi,\ 7\pi/6 + 2k\pi,\ 11\pi/6 + 2k\pi\}$.

**Check.** At $\theta = \pi/2$ the equation reads $2 - 1 - 1 = 0$, and at $7\pi/6$ it reads $2(1/4) + 1/2 - 1 = 0$, both satisfied.

### Counterexample

Not every root of the quadratic corresponds to an angle, and keeping an out-of-range root invents solutions. The equation $\sin^2\theta + 3\sin\theta + 2 = 0$ factors as $(\sin\theta + 1)(\sin\theta + 2)$, with roots $-1$ and $-2$; the second is impossible, and only $\theta = 3\pi/2$ solves the original. The range check is a necessary step, not a formality.
