# Multivariable Fourier transform

The multivariable Fourier transform decomposes a function of several variables into frequencies. On a finite grid it becomes a finite sum with alternating signs.

## Zero frequency

The zero-frequency coefficient is the sum of all values on the grid. It measures the total mass of the signal. For a 2 by 2 array it is the sum of the four entries.

## An alternating coefficient

The coefficient at frequency one in the first direction alternates the signs across that direction. For a 2 by 2 array it is f00 minus f01 plus f10 minus f11. The pattern is the discrete version of a cosine wave.

## The inverse transform

The inverse transform reconstructs the array from its coefficients. Each value is an average of the coefficients with alternating signs. The two transforms are inverses up to the normalising factor.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Fourier coefficients from orthogonality)

On $[-\pi,\pi]$ the functions $1,\cos nx,\sin nx$ are pairwise orthogonal with respect to $\int_{-\pi}^{\pi}fg\,dx$, and every square-integrable $f$ has

$$a_n=\frac1\pi\int_{-\pi}^{\pi}f(x)\cos nx\,dx,\qquad b_n=\frac1\pi\int_{-\pi}^{\pi}f(x)\sin nx\,dx,$$

with $a_0=\frac1\pi\int f$; the partial sums converge to $f$ in mean square, and to $\tfrac12(f(x^+)+f(x^-))$ at points of jump.

## Proof

Orthogonality is the product-to-sum formula: $\int\cos nx\cos mx\,dx$ is $\pi$ when $n=m\ne0$ and $0$ otherwise, and similarly for sines, while every sine-cosine product integrates to zero over a full period. Multiplying the series by $\cos mx$ and integrating term by term therefore isolates $a_m$; the same argument with $\sin mx$ isolates $b_m$. Mean-square convergence is the completeness of this orthogonal system in $L^2[-\pi,\pi]$.

## Worked example

Expand the square wave $f=1$ on $(0,\pi)$ and $f=-1$ on $(-\pi,0)$.

**Step 1.** $f$ is odd, so every $a_n=0$ and only sines survive.

**Step 2.** $b_n=\frac1\pi\left[\int_{-\pi}^0(-\sin nx)dx+\int_0^{\pi}\sin nx\,dx\right]=\frac{2}{\pi}\int_0^{\pi}\sin nx\,dx=\frac{2(1-\cos n\pi)}{n\pi}$.

**Step 3.** So $b_n=0$ for even $n$ and $b_n=\frac{4}{n\pi}$ for odd $n$.

**Step 4.** At $x=\pi/2$, $\sin((2k+1)\pi/2)=(-1)^k$, so the series is $\frac{4}{\pi}\left(1-\frac13+\frac15-\cdots\right)=\frac{4}{\pi}\cdot\frac{\pi}{4}=1$.

**Answer.** $f(x)=\frac{4}{\pi}\sum_{k\ge0}\frac{\sin((2k+1)x)}{2k+1}$ on $(-\pi,\pi)$, with value $0$ at $0$ and $\pm\pi$.

**Check.** The Leibniz series $\sum(-1)^k/(2k+1)=\pi/4$ reproduces the jump value $1$ exactly, and the coefficients decay like $1/n$ as a jump demands.

### Common mistake

Expecting uniform convergence of a series whose coefficients are only $O(1/n)$. Near a jump the partial sums overshoot by about $9\%$ of the jump (the Gibbs phenomenon); the overshoot does not shrink with more terms, only narrows.
