# Phasors and phase angle

A phasor represents a sinusoid by a complex number with magnitude and phase.

## The idea

A phasor represents a sinusoid by a complex number with magnitude and phase. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a+bi, the magnitude is sqrt(a^2+b^2). Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The real and imaginary parts identify the phase. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Phasor addition)

A sinusoid $A\cos(\omega t + \phi)$ is represented by the complex phasor $A e^{i\phi}$, and the sum of sinusoids of the same frequency corresponds to the sum of their phasors. The resultant has amplitude the modulus and phase the argument of the phasor sum.

## Proof

By Euler's formula, $A\cos(\omega t + \phi) = \operatorname{Re}(A e^{i\phi}e^{i\omega t})$. Taking the real part commutes with addition, so summing sinusoids sums the complex coefficients multiplying $e^{i\omega t}$. The resulting complex number has a modulus and argument that give the amplitude and phase of the sum.

## Worked example

Add $3\cos\omega t$ and $4\cos(\omega t + \pi/2)$.

**Step 1.** Phasors $3$ and $4i$.

**Step 2.** The sum is $3 + 4i$, with modulus $5$ and argument $\arctan(4/3) \approx 53.13^\circ$.

**Step 3.** The resultant is $5\cos(\omega t + 0.927)$.

**Answer.** The sum has amplitude $5$ and phase $0.927$ rad.

**Check.** At $t = 0$ the sum is $3 + 0 = 3$, and the model gives $5\cos(0.927) \approx 3$, consistent.

### Counterexample

Phasors add only for a single frequency, and mixing frequencies destroys the representation. The sum $\cos t + \cos 2t$ is not a sinusoid at all, and treating $1$ and $1$ as phasors would wrongly give amplitude $2$ at some single frequency. The phasor method is a fixed-frequency tool, and its assumptions must be checked.
