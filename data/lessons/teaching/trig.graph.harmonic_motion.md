# Simple Harmonic Motion

## The Motion Model

Simple harmonic motion is described by a sinusoidal displacement such as d = A cos(omega t). The amplitude is A.

The angular frequency omega controls how quickly the motion repeats, and the period is 2 pi divided by omega.

The equilibrium position is the midline of the motion, not necessarily zero.

## Amplitude and Period

The maximum displacement from equilibrium equals the amplitude. The time for one complete cycle is the period.

If the displacement ranges from -4 to 4, the amplitude is 4 and the midline is 0.

Frequency is the number of cycles per second, the reciprocal of the period in seconds.

## Reading a Motion Graph

A maximum occurs when the cosine term equals one, and a minimum when it equals minus one.

The velocity is zero at the extremes and greatest at equilibrium, which is why a pendulum pauses at each end.

Check the units of time in the model; the period is measured in the same unit as the input.


Real motion loses energy, so a true physical oscillation is damped rather than perfectly sinusoidal. The undamped model is still the right first approximation, and it names the amplitude and period that a damped graph gradually loses.

## Theorem (Simple harmonic motion)

A mass on a spring displaced from equilibrium obeys $x(t) = A\cos(\omega t + \phi)$ with $\omega = \sqrt{k/m}$ for spring constant $k$ and mass $m$. The period is $2\pi\sqrt{m/k}$, independent of amplitude.

## Proof

Hooke's law gives $m x'' = -kx$, a linear differential equation whose solutions are sinusoidal with angular frequency $\sqrt{k/m}$. The general solution is the stated cosine with amplitude and phase set by initial conditions. The period follows from the angular frequency and does not involve $A$, which is the isochronism of small oscillations.

## Worked example

A $0.5$ kg mass on a spring of constant $8$ N/m is pulled $0.1$ m and released.

**Step 1.** $\omega = \sqrt{8/0.5} = 4$ rad/s.

**Step 2.** $x(t) = 0.1\cos(4t)$.

**Step 3.** The period is $2\pi/4 = \pi/2 \approx 1.571$ s.

**Answer.** The motion is $x(t) = 0.1\cos 4t$ with period $\pi/2$ s.

**Check.** At $t = \pi/8$ the displacement is $0.1\cos(\pi/2) = 0$, a quarter period after release, as expected.

### Counterexample

The period does not depend on amplitude in the linear model, and adding amplitude to the formula is a real error. Doubling the initial displacement doubles the speed at every point but leaves the period unchanged. A formula with $A$ inside the cosine's frequency would predict a slower oscillation for larger swings, which contradicts the harmonic approximation.
