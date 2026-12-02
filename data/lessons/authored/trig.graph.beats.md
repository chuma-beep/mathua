# Beats in combined waveforms

Two waves of nearly equal frequency add to a fast wave whose loudness rises and falls at the difference of the two frequencies; that slow rise and fall is the beat.

## Adding two close frequencies

The sum-to-product identity does the work. Taking waves of 440 and 444 cycles per second,
\(\cos(880\pi t) + \cos(888\pi t) = 2\cos(4\pi t)\cos(884\pi t)\). The first factor is slow. The
second carries the average of the two frequencies, 442 cycles per second. The sum is a single fast
wave whose amplitude is \(2|\cos 4\pi t|\).

## The beat frequency

The amplitude factor completes a cycle every 0.5 seconds. Its absolute value peaks twice per
cycle, so the loudness peaks 4 times per second. That count is the difference of the two
frequencies, 444 - 440 = 4. Two forks at 256 and 260 cycles per second beat 4 times per second.
The same pair an octave higher, at 512 and 516, also beats 4 times per second.

## Counting beats over time

Beats accumulate at the difference frequency, so the number heard in a span is that frequency
times the length of the span. The 440 and 444 pair gives 4 beats in one second and 40 in ten
seconds. The 256 and 260 pair gives 3 beats in three quarters of a second. As the difference
shrinks the beats slow down. At zero difference the loudness is steady.

The beat rate is the frequency difference and nothing else.

## Theorem (Beats from two close frequencies)

The sum $\cos(\omega_1 t) + \cos(\omega_2 t)$ equals $2\cos\left(\frac{\omega_1-\omega_2}{2}t\right)\cos\left(\frac{\omega_1+\omega_2}{2}t\right)$, an oscillation at the mean frequency with an amplitude modulated at half the difference frequency. The beat frequency is $|\omega_1 - \omega_2|/(2\pi)$.

## Proof

The sum-to-product formula gives the factorisation directly. The first factor varies slowly when the frequencies are close and acts as an amplitude; it completes one full cycle when $\frac{\omega_1-\omega_2}{2}t$ increases by $\pi$, giving the beat period $2\pi/|\omega_1-\omega_2|$ and hence the beat frequency.

## Worked example

Two tuning forks at $440$ Hz and $444$ Hz sound together. Find the beat frequency.

**Step 1.** The difference is $4$ Hz.

**Step 2.** The amplitude modulation completes a cycle at $|f_1 - f_2| = 4$ per second.

**Step 3.** The perceived loudness pulses four times a second.

**Answer.** The beat frequency is $4$ Hz.

**Check.** The sum-to-product factor oscillates at $2$ Hz in its argument, and the audible pulse count is twice that, $4$ per second, consistent.

### Counterexample

The beat frequency is the difference, not half of it, and reporting the argument's rate doubles the error. For $440$ and $444$ Hz the modulation factor runs at $2$ Hz while the loudness maxima occur at $4$ Hz, because the cosine goes through a full loud-soft-loud cycle twice as fast as a full signed cycle. Careless reading of the formula gives $1$ beat per second instead of $2$ in the other convention.
