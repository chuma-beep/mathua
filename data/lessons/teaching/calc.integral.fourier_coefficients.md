# Fourier Coefficients

**Fourier coefficients:** the numbers that weight the sine and cosine terms in a periodic function's series, computed as integrals of the function against each basis function.

## The coefficients as projections

A periodic function is written as a sum of sines and cosines, and the coefficient of each basis function is the integral of the function against that basis function over a full period, divided by the integral of the basis function squared. The division makes the coefficients the coordinates of the function in an orthogonal basis, exactly as a vector's coordinates are its dot products with the basis vectors. The sines and cosines are orthogonal over the period, so each coefficient is computed independently of the others.

## Even and odd functions

If the function is odd, the cosine coefficients vanish because the product of an odd and an even function is odd and integrates to zero over a symmetric period, and only the sine terms remain. If the function is even, the sine coefficients vanish instead. The function equal to its own input on a symmetric interval is odd, so its series has only sine terms, and its n-th sine coefficient is a simple alternating multiple of the reciprocal of the index. This parity shortcut removes half the integrals before any work is done.

## Convergence and the series

Under mild conditions the Fourier series converges to the function at points of continuity and to the average of the one-sided limits at a jump. The coefficients tend to zero, because a bounded function times a bounded oscillating basis integrates to something small. Squaring the coefficients and summing recovers the mean square of the function, by Parseval's identity, which is the energy statement of the series. The series is the standard way to solve heat and wave problems with periodic data.

## Worked example

Find the Fourier sine coefficients of $f(x)=x$ on $(-\pi,\pi)$.

The function is odd, so every cosine coefficient is zero. For $n\ge 1$,

$$b_n=\frac{1}{\pi}\int_{-\pi}^{\pi}x\sin nx\,dx.$$

An antiderivative is $-\frac{x\cos nx}{n}+\frac{\sin nx}{n^2}$, so

$$\int_{-\pi}^{\pi}x\sin nx\,dx=-\frac{2\pi\cos n\pi}{n}=\frac{2\pi(-1)^{n+1}}{n}.$$

Therefore

$$b_n=\frac{2(-1)^{n+1}}{n},\qquad x\sim 2\sum_{n=1}^\infty \frac{(-1)^{n+1}}{n}\sin nx.$$

At $x=\pi/2$ the sines repeat $1,0,-1,0$, so the series becomes twice Leibniz's series,

$$2\left(1-\frac13+\frac15-\cdots\right)=2\cdot\frac{\pi}{4}=\frac{\pi}{2},$$

which is the value of $f(\pi/2)$.

## Derivation

The functions $1,\cos nx,\sin nx$ are orthogonal on $(-\pi,\pi)$: the integral of a product of two different ones is zero, while

$$\int_{-\pi}^{\pi}\cos^2 nx\,dx=\int_{-\pi}^{\pi}\sin^2 nx\,dx=\pi.$$

Suppose $f(x)=a_0/2+\sum(a_n\cos nx+b_n\sin nx)$ converges uniformly. Multiplying by $\cos mx$ and integrating term by term kills every term except $a_m\cos mx$, because of orthogonality. Hence

$$a_m=\frac{1}{\pi}\int_{-\pi}^{\pi}f(x)\cos mx\,dx.$$

The same argument with $\sin mx$ gives $b_m$. Uniform convergence is what licenses the term-by-term integration; for a merely integrable function the formulas still define the coefficients, and the series is interpreted in the mean-square sense.
