# Aliasing

Aliasing occurs when a signal is sampled too slowly. High frequencies then appear as lower frequencies in the sampled data.

## The Nyquist limit

The Nyquist frequency is half the sampling rate. Frequencies above it cannot be represented unambiguously.

To avoid aliasing, sample faster than twice the highest frequency in the signal.

The limit is a property of the sampling process, not of the reconstruction algorithm.

## Folding frequencies

A frequency \(f\) sampled at \(f_s\) appears at \(|f-kf_s|\) for an integer \(k\) that brings it below Nyquist.

The alias is not a physical lower frequency. It is the same samples interpreted at a different frequency.

Two different frequencies can produce identical samples, so the original cannot be recovered without more information.

## Preventing aliasing

An anti-aliasing filter removes frequencies above Nyquist before sampling. Increasing the sampling rate also raises the limit.

Once aliasing has occurred, no post-processing can separate the folded frequencies in general.

A higher sampling rate costs storage and power, so the filter and rate are chosen together.

## Theorem (sampling above the Nyquist rate avoids aliasing)

A signal with frequencies below $f_s/2$ is determined by samples taken at rate $f_s$; a component at frequency $f>f_s/2$ appears at the alias $|f-f_s|$, so distinct frequencies become indistinguishable after sampling.

## Proof

Sampling multiplies the spectrum by a comb of period $f_s$, so the spectrum is repeated every $f_s$ and the copies overlap unless the original support lies in $(-f_s/2,f_s/2)$. When a component lies above the Nyquist frequency its copy falls into the baseband at $f-f_s$, which is why the sampled sequence is identical to that of a lower-frequency signal.

## Worked example

**Step 1.** Sample $\cos(2\pi\cdot7t)$ at $f_s=10$ Hz, so $t_n=0.1n$.
**Step 2.** The samples are $\cos(1.4\pi n)=\cos(2\pi n-0.6\pi n)=\cos(0.6\pi n)$.
**Step 3.** That is exactly the sampling of $\cos(2\pi\cdot3t)$, the alias at $|7-10|=3$ Hz.

**Answer.** the 7 Hz component is indistinguishable from 3 Hz.

**Check.** Both signals give the same samples at every $n$, so no reconstruction from these samples can separate them.

### Common mistake

raising the sample rate after the data are taken; aliasing is irreversible once the samples exist.
