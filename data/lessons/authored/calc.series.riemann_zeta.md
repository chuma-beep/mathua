# The Riemann zeta function as a series

## The defining series

The zeta function is the series \(\zeta(s) = \sum_{n=1}^{\infty} n^{-s}\). At \(s = 2\) the first four terms are 1, 0.25, 0.1111 and 0.0625, whose sum is 1.4236 against the true value 1.6449. The gap is the tail. It shrinks as more terms are added.

## Convergence for s greater than one

For \(s > 1\) the terms \(n^{-s}\) decrease and the integral test bounds the tail by \(\int_N^\infty x^{-s} dx = N^{1-s}/(s-1)\). At \(s = 2\) and \(N = 10\) that bound is 0.1, so the partial sum is within a tenth of the limit. At \(s = 1\) the same integral has no finite value.

## Special values

The even values are known exactly. \(\zeta(2) = \pi^2/6 \approx 1.6449\), \(\zeta(4) = \pi^4/90 \approx 1.0823\) and \(\zeta(6) = \pi^6/945 \approx 1.0173\). Odd values above one have no closed form of this kind. At \(s = 1\) the series is the harmonic series, which diverges.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

At \(s=2\) the partial sums approach \(\zeta(2)=\pi^2/6=1.644934\). The first ten terms total \(1.549768\), so the tail is \(0.095166\), below the integral bound \(1/10=0.1\). At \(s=4\) the first ten terms give \(1.082037\) against \(\zeta(4)=\pi^4/90=1.082323\), with the tail below \(1/(3\cdot10^3)=0.000333\). At \(s=1\) the series is harmonic and diverges. The values at even integers are known in closed form, \(\zeta(2n)=\pi^{2n}\) times a rational number, while the odd values remain less tractable; \(\zeta(3)=1.2020569\) is Apéry's constant.

## Derivation

For \(s>1\), comparison with the integral gives convergence:
\[
\sum_{n=1}^{N}n^{-s}\le1+\int_1^Nx^{-s}\,dx=1+\frac{1-N^{1-s}}{s-1}<\frac{s}{s-1}.
\]
The Euler product follows from the geometric series and unique factorisation:
\[
\prod_p\left(1-p^{-s}\right)^{-1}
=\prod_p\left(1+p^{-s}+p^{-2s}+\cdots\right)
=\sum_{n\ge1}n^{-s},
\]
because expanding the product chooses one power of each prime and every positive integer has exactly one such factorisation. The product converges absolutely for \(s>1\) and diverges as \(s\to1^+\), where the harmonic series sits. The eta identity
\[
\eta(s)=\sum_{n\ge1}\frac{(-1)^{n-1}}{n^s}=(1-2^{1-s})\zeta(s)
\]
continues \(\zeta\) to \(\operatorname{Re}s>0\) with a simple pole at \(s=1\) of residue one, since \(\eta(1)=\ln2\) and \(1-2^{1-s}\sim(s-1)\ln2\). Further continuation uses the functional equation, which relates \(\zeta(s)\) to \(\zeta(1-s)\).
