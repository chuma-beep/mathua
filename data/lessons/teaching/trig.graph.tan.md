# Graph of the Tangent Function

**Tangent graph:** the graph of the tangent repeats every 180 degrees, crosses zero at whole turns and half turns, and has vertical asymptotes where the cosine vanishes.

## Shape and period

The tangent is the sine divided by the cosine, so it rises from zero at a whole turn, increases without bound as the angle approaches ninety degrees, and reappears on the other side of the asymptote at minus infinity. One full branch runs from minus ninety to plus ninety, and the whole picture repeats every 180 degrees because both the sine and the cosine change sign under a half turn and their ratio does not. The graph has no amplitude, since the tangent is unbounded.

## Asymptotes and zeros

The vertical asymptotes sit at the angles where the cosine is zero, which are ninety degrees plus whole multiples of 180. The zeros sit at the angles where the sine is zero, which are whole multiples of 180, so each branch crosses the axis once at its midpoint. Between an asymptote and the next, the tangent increases strictly from minus infinity to plus infinity, which makes each branch one-to-one and invertible on that interval.

## Transformations

A coefficient inside the angle compresses the branches, and the period becomes 180 divided by the absolute value of that coefficient. A coefficient in front stretches the graph vertically without moving the asymptotes, and a constant added shifts the whole picture up or down. A constant added inside the angle shifts the asymptotes and the zeros together, which is why the phase shift of a tangent graph is read from where a zero lands rather than from a peak.

## Theorem (Graph of the tangent)

The graph of $y = \tan x$ consists of branches on $(-\pi/2 + k\pi, \pi/2 + k\pi)$, each increasing from $-\infty$ to $+\infty$, with vertical asymptotes at the excluded points and zeros at multiples of $\pi$.

## Proof

On each branch the cosine does not vanish and the derivative $\sec^2 x$ is positive, so the tangent increases strictly and, by the limits at the endpoints, covers $\mathbb{R}$. The zeros occur where the sine vanishes, and the asymptotes where the cosine does. The period $\pi$ repeats the branch.

## Worked example

Locate the asymptotes and zeros of $y = \tan(2x)$ on $[0, \pi]$.

**Step 1.** Zeros where $2x = k\pi$, that is $x = k\pi/2$, giving $0, \pi/2, \pi$.

**Step 2.** Asymptotes where $2x = \pi/2 + k\pi$, that is $x = \pi/4 + k\pi/2$, giving $\pi/4, 3\pi/4$.

**Step 3.** The branches lie between consecutive asymptotes.

**Answer.** Zeros at $0, \pi/2, \pi$; asymptotes at $\pi/4$ and $3\pi/4$.

**Check.** At $x = \pi/8$ the tangent is $\tan(\pi/4) = 1$, between the first asymptote and the first zero, consistent with the branch rising.

### Counterexample

The tangent's period is $\pi$, not $2\pi$, and using the sine's period doubles the spacing of the branches. The zeros of $\tan x$ occur every $\pi$, whereas those of $\sin x$ occur every $\pi$ as well but its extrema repeat every $2\pi$. Confusing the two periods misaligns every feature of the graph.
