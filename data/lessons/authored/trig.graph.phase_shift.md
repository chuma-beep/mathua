# The phase shift of a sinusoid

## Moving a wave sideways

The coefficient on \(x\) sets how fast a wave repeats and the constant inside sets where it starts:
in \(y = A\sin(Bx - C)\) the wave's shape and period come from \(B\), and the constant \(C\) slides
the whole graph along the horizontal axis.

That slide is the phase shift, and it is measured in the same units as \(x\) rather than as a length
along the graph.

## Why the shift is C over B

The shift is found by asking where the argument reaches zero, because a sine starts a period at
zero. Solving \(Bx - C = 0\) gives \(x = C/B\), so an equation written as
\(y = A\sin(B(x - C/B))\) is the same wave with the shift shown directly.

Dividing is the step that is easy to skip. A constant of \(60^{\circ}\) with a coefficient of 2 is a
shift of \(30^{\circ}\), not \(60^{\circ}\), because the coefficient compresses the axis and every
horizontal distance with it.

## Reading the sign

A negative constant shifts the wave to the right, and a positive one shifts it left, which is the
opposite of what the sign suggests on first reading. Written with a plus,
\(y = A\sin(Bx + C)\) is \(y = A\sin(B(x + C/B))\), so the argument reaches zero at a negative \(x\)
and the graph has already started before the axis.

Remembering it as "the shift solves \(Bx = C\)" removes the sign question: whatever value makes the
argument zero is where the wave begins, and that value carries its own sign.

## Theorem (Phase shift and frequency)

Writing $A\sin(Bx + \Phi)$ shows a phase shift of $-\Phi/B$; equivalently $A\sin(B(x - C))$ shifts right by $C$. The graph of $\sin(Bx + \Phi)$ is the graph of $\sin(Bx)$ translated by $-\Phi/B$.

## Proof

$A\sin(Bx + \Phi) = A\sin(B(x + \Phi/B))$, so the argument is zero where $x = -\Phi/B$, which is the point shifted to the origin's role. Comparing with the unshifted function, every feature moves by that amount. The sign is negative because the argument increases with $x$, so a positive $\Phi$ shifts the graph left.

## Worked example

Find the phase shift of $y = \sin(3x - \pi/4)$.

**Step 1.** Factor: $3x - \pi/4 = 3(x - \pi/12)$.

**Step 2.** The shift is $\pi/12$ to the right.

**Step 3.** The period is $2\pi/3$, so the shift is one eighth of a period.

**Answer.** Phase shift $\pi/12$ right.

**Check.** The zero formerly at $x = 0$ is now at $x = \pi/12$, since $\sin(3\cdot\pi/12 - \pi/4) = \sin 0 = 0$.

### Counterexample

The phase shift is not the constant term, and using $\pi/4$ instead of $\pi/12$ displaces the graph by three times too much. The constant is in the argument's scale, so it must be divided by $B$. This error is common when the coefficient is not $1$, and it changes every feature's position.
