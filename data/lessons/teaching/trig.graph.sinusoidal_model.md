# Sinusoidal Models

## Midline and Amplitude

A sinusoidal graph oscillates around a midline. The amplitude is half the distance between the maximum and minimum values.

If the maximum is 9 and the minimum is 3, the midline is 6 and the amplitude is 3. Both come from the same two numbers.

The midline is a vertical shift, so it appears as a constant added to the sine or cosine term.

## Period and Frequency

The period is the horizontal length of one complete cycle. For y = a sin(bx) + d, the period is 360 divided by b in degrees.

Frequency counts cycles per unit and is the reciprocal of the period. A shorter period means a higher frequency.

A phase shift moves the cycle left or right without changing its shape, amplitude or period.

## Building a Model

Choose sine or cosine according to the starting value, then set amplitude, period, phase shift and midline in that order.

Test the model at the start, at a quarter period and at half a period. The values should match the described maximum, midline and minimum.

State the domain in which the model makes sense; a periodic model may not apply outside the observed interval.

## Theorem (Fitting a sinusoid to data)

Given a periodic quantity with maximum $M$, minimum $m$, period $P$ and a known time $t_0$ of maximum, the model is $y = \frac{M-m}{2}\cos\left(\frac{2\pi}{P}(t - t_0)\right) + \frac{M+m}{2}$.

## Proof

The amplitude is half the range and the vertical shift is the midpoint, since the cosine oscillates symmetrically about the midline. The period fixes the angular frequency, and the phase is chosen so that the cosine attains its maximum $1$ at $t = t_0$. Expanding gives the stated model.

## Worked example

Tides rise to $3.2$ m and fall to $0.4$ m with a period of $12.4$ h, high tide at $04{:}00$.

**Step 1.** Amplitude $(3.2 - 0.4)/2 = 1.4$ and midline $(3.2+0.4)/2 = 1.8$.

**Step 2.** Angular frequency $2\pi/12.4 \approx 0.507$.

**Step 3.** The model is $1.4\cos(0.507(t - 4)) + 1.8$ with $t$ in hours.

**Answer.** $h(t) = 1.4\cos(0.507(t-4)) + 1.8$.

**Check.** At $t = 4$ the cosine is $1$ and the height is $3.2$, the maximum, as required.

### Counterexample

A sinusoidal model does not fit every periodic phenomenon, and forcing one distorts the data. Tides are not exactly sinusoidal because of the two-bulge geometry and coastal effects, and a single cosine can be off by tens of centimetres. The model is an approximation with a stated period, and treating it as exact physics is overreach.
