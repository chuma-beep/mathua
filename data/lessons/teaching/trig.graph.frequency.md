# Frequency and Period

## Period from the Coefficient

For y = sin(bx), the period is 360/b degrees, or 2 pi/b radians. A larger b compresses the graph horizontally.

For y = cos(bx), the same rule applies. The coefficient b does not change the amplitude.

The period is always positive, so use the absolute value of b.

## Frequency

Frequency is the number of cycles in one unit of the horizontal variable. It is the reciprocal of the period.

A period of 180 degrees corresponds to two cycles in 360 degrees, so the frequency is two per full turn.

In applications, frequency is often measured in hertz, which counts cycles per second.

## Comparing Graphs

Two sine graphs with different b values have different periods but the same shape and amplitude.

The graph with the larger coefficient completes more cycles in the same window. Count the cycles to estimate the ratio of the coefficients.

A phase shift changes where a cycle starts but not how long it lasts.


Period and frequency describe the same feature from opposite directions, so a question may give either one. Convert first, then compare graphs by counting cycles in a fixed window rather than by comparing coefficients directly.

## Theorem (Frequency and angular frequency)

For $y = A\sin(2\pi f t + \phi)$, the frequency is $f$ cycles per unit time and the angular frequency is $\omega = 2\pi f$ radians per unit time. The period is $T = 1/f = 2\pi/\omega$.

## Proof

The argument advances by $2\pi f$ per unit time, so it advances by $2\pi$ — one full cycle — in time $1/f$. The angular frequency is the rate of change of the argument, hence $2\pi f$. The period is the reciprocal of the frequency by definition.

## Worked example

A wave has period $0.02$ s. Find its frequency and angular frequency.

**Step 1.** $f = 1/T = 50$ Hz.

**Step 2.** $\omega = 2\pi\cdot50 = 100\pi$ rad/s.

**Step 3.** The model is $y = A\sin(100\pi t + \phi)$.

**Answer.** Frequency $50$ Hz, angular frequency $100\pi$ rad/s.

**Check.** In $0.02$ s the argument advances by $100\pi\cdot0.02 = 2\pi$, one full cycle, as required.

### Counterexample

Frequency and angular frequency differ by $2\pi$, and substituting one for the other changes the period by that factor. A wave with $\omega = 6$ rad/s has frequency $6/(2\pi) \approx 0.955$ Hz, not $6$ Hz. Mixing the two units is a common error in signal problems and shifts every predicted timing.
