# Amplitude

## How far a wave swings

A sine or cosine graph oscillates about a middle line, and the amplitude is how far it rises above
that line or falls below it. The wave reaches the midline plus the amplitude at each peak and the
midline minus the amplitude at each trough.

The amplitude is therefore one number that describes the size of the swing, independent of where the
wave starts or how quickly it repeats.

## Amplitude is a distance

In \(y = a\sin(x)\) the amplitude is \(|a|\), the absolute value of the coefficient in front of the
function. The absolute value is not a technicality: amplitude measures a distance, and a distance is
never negative.

A coefficient of -4 gives an amplitude of 4. The minus sign reflects the wave over the
horizontal axis, swapping peaks and troughs, but a peak of height 4 below the midline is still
4 from it.

## What amplitude is not

The coefficient does not set the period. A multiplier inside the function, as in \(\sin(bx)\),
changes how many cycles fit into a fixed interval, and that is a separate quantity from how tall
each cycle is.

Keeping the two separate is the point of naming them. Amplitude is vertical size; period is
horizontal spacing; they are set by different parts of the expression and can be changed one at a
time.

## Theorem (Amplitude of a sinusoid)

For $y = A\sin(B(x - C)) + D$ with $A \ne 0$, the amplitude is $|A|$, the period is $2\pi/|B|$, the phase shift is $C$, and the vertical shift is $D$. The graph oscillates between $D - |A|$ and $D + |A|$.

## Proof

The sine factor ranges over $[-1,1]$, so multiplying by $A$ and adding $D$ gives the range $[D - |A|, D + |A|]$, and the amplitude is half the difference of the extremes, namely $|A|$. The period is determined by $B$ because the sine repeats when $B(x - C)$ increases by $2\pi$. The horizontal translation by $C$ is the phase shift.

## Worked example

Describe $y = -3\sin(2x - \pi) + 1$.

**Step 1.** Write it as $-3\sin(2(x - \pi/2)) + 1$.

**Step 2.** Amplitude $3$, period $\pi$, phase shift $\pi/2$ right, vertical shift $1$.

**Step 3.** The range is $[-2, 4]$.

**Answer.** The graph oscillates between $-2$ and $4$ with period $\pi$.

**Check.** At $x = \pi/2$ the sine is $0$ so $y = 1$, the midline, and at $x = 3\pi/4$ the sine is $-1$ so $y = 4$, the maximum.

### Counterexample

Amplitude is not the coefficient when it is negative, and reading $-3$ as an amplitude of $-3$ misplaces the graph. The amplitude is $|-3| = 3$, while the negative sign reflects the wave across the midline. Treating the sign as part of the amplitude reverses the peaks and troughs relative to the model.
