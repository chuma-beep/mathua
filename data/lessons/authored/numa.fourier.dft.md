# The discrete Fourier transform

The discrete Fourier transform writes a finite signal as a sum of complex exponentials. Each coefficient measures one frequency.

## The transform

For a length-\(N\) signal, \(X_k=\sum_{n=0}^{N-1}x_n e^{-2\pi i kn/N}\). The index \(k\) labels the frequency.

The zero-frequency coefficient \(X_0\) is the sum of the samples. It measures the average or DC level.

The transform is linear, so the DFT of a sum is the sum of the DFTs.

## Special coefficients

At \(k=N/2\), the exponential alternates sign. The coefficient is the alternating sum of the samples.

For a real signal, the remaining coefficients come in conjugate pairs. The transform still has \(N\) complex outputs.

The Nyquist coefficient is real for a real signal, which is why it can be read as an alternating sum.

## Computational cost

A direct evaluation of all \(N\) outputs costs \(N^2\) complex multiplications. The FFT reduces that to order \(N\log N\).

The DFT is the mathematical object. The FFT is an algorithm for computing it quickly.

The saving matters most when \(N\) is large, which is why real-time signal processing depends on the FFT.

## Theorem (the discrete Fourier transform is a unitary change of basis)

For $x\in\mathbb C^N$, $X_k=\sum_{n=0}^{N-1}x_ne^{-2\pi ikn/N}$, and the inverse is $x_n=\frac1N\sum_kX_ke^{2\pi ikn/N}$; the map is unitary up to the factor $N$, so $\sum|X_k|^2=N\sum|x_n|^2$.

## Proof

Let $\omega=e^{-2\pi i/N}$ and $F_{kn}=\omega^{kn}$. Then $(F^{\mathsf T}F)_{mn}=\sum_k\omega^{km}\omega^{-kn}=\sum_k\omega^{k(m-n)}$, a geometric sum that is $N$ when $m=n$ and 0 otherwise because $\omega^{m-n}\neq1$. Hence $F^{\mathsf T}F=NI$ and the inverse formula follows; the norm identity is the same statement.

## Worked example

**Step 1.** $x=(1,0,1,0)$, $N=4$.
**Step 2.** $X_k=1+(-1)^k$, giving $X=(2,0,2,0)$.
**Step 3.** $\sum|X_k|^2=8$ and $N\sum|x_n|^2=4\cdot2=8$.

**Answer.** $X=(2,0,2,0)$.

**Check.** Inverting: $\frac14(2+2,0,2+2,0)=(1,0,1,0)$, recovering the signal.

### Common mistake

using the forward formula for the inverse, which reflects the spectrum and gives $x$ reversed.
