# Convergence of Fourier series

Fourier coefficients measure the frequency content of a periodic function. Their decay controls the convergence of the Fourier series.

## Coefficient decay

Smooth functions have rapidly decaying Fourier coefficients. A coefficient of the form a over n to the p decays at rate p. The exponent is the relevant convergence parameter.

## The Dirichlet kernel

The Dirichlet kernel is the finite sum of exponentials. At zero its value is the number of terms, 2n plus 1. Its oscillations explain the Gibbs phenomenon.

## Pointwise values

At a point, a finite Fourier polynomial is the sum of its coefficients times the corresponding exponentials. At zero the exponentials are all one. The value is the sum of the coefficients.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Dirichlet's theorem for Fourier series)

Let $f$ be $2\pi$-periodic and piecewise $C^1$, with one-sided limits $f(x^\pm)$ and one-sided derivatives at every point. Then the Fourier series of $f$ at $x$ converges to $\frac{f(x^+) + f(x^-)}{2}$.

## Proof

The $N$-th partial sum is $S_N(x) = \frac{1}{2\pi}\int_{-\pi}^{\pi} f(x - t)D_N(t)\,dt$ with the Dirichlet kernel $D_N(t) = \frac{\sin((N+1/2)t)}{\sin(t/2)}$, which has integral $2\pi$. Subtracting the claimed limit and using $\frac{1}{2\pi}\int_0^{\pi} D_N(t)\,dt = \frac{1}{2}$, the error becomes $\frac{1}{2\pi}\int_0^{\pi} \left[g(t) + g(-t)\right]\sin((N+1/2)t)\,dt$ with $g(t) = \frac{f(x-t) - f(x^-)}{\sin(t/2)}$, which is integrable by the one-sided differentiability. The Riemann–Lebesgue lemma then makes the integral tend to $0$.

## Worked example

Expand the square wave $f(x) = -1$ on $(-\pi, 0)$ and $f(x) = 1$ on $(0, \pi)$.

**Step 1.** The coefficients are $a_n = 0$ and $b_n = \frac{2}{\pi}\int_0^{\pi}\sin(nt)\,dt = \frac{2(1 - (-1)^n)}{n\pi}$, so $b_n = 4/(n\pi)$ for odd $n$ and $0$ for even $n$.

**Step 2.** At $x = \pi/2$ the function is continuous, with value $1$.

**Step 3.** The series is $\frac{4}{\pi}\left(\sin \frac{\pi}{2} + \frac{1}{3}\sin\frac{3\pi}{2} + \cdots\right) = \frac{4}{\pi}\left(1 - \frac{1}{3} + \frac{1}{5} - \cdots\right)$.

**Answer.** $\frac{4}{\pi}\left(1 - \frac13 + \frac15 - \cdots\right) = 1$, giving $\sum_{k\ge0}\frac{(-1)^k}{2k+1} = \frac{\pi}{4}$.

**Check.** The partial sum of the first five odd reciprocals is $1 - 0.333 + 0.2 - 0.143 + 0.111 = 0.835$, near $0.785$.

### Counterexample

Continuity alone does not force convergence of the Fourier series. Du Bois-Reymond constructed a continuous $2\pi$-periodic function whose Fourier series diverges at a point, and later examples diverge on a dense set. The theorem above needs the piecewise differentiability, and Carleson's theorem shows that mere square-integrability gives convergence almost everywhere, so the boundary between the two is delicate.
