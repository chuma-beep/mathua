# Integrals of powers of sine and cosine

An integral of a power of sine or cosine is evaluated by reducing the exponent until the remaining integral is elementary.

## The reduction formula

Integration by parts gives

\[
\int \sin^{n}x\,dx = -\frac{1}{n}\sin^{n-1}x\cos x + \frac{n-1}{n}\int \sin^{n-2}x\,dx.
\]

Applied to \(n = 3\), the result is \(-\frac{1}{3}\sin^{2}x\cos x - \frac{2}{3}\cos x\). On the
interval from 0 to \(\pi/2\) this evaluates to \(2/3\), since the cosine terms vanish at the top
limit and contribute \(1 - 1/3\) at the bottom. Each application lowers the exponent by two, so
the reduction trades a power of the sine for a cosine outside the integral.

## Odd and even powers

An odd power yields to the substitution \(u = \cos x\). An even power needs the double-angle
identity instead. For \(\sin^{2}x = (1 - \cos 2x)/2\) the integral from 0 to \(\pi/2\) is
\(\pi/4 \approx 0.7854\); the integral of \(\sin^{4}x\) over the same interval is
\(3\pi/16 \approx 0.5890\).

## Wallis products

Writing \(W_{n}\) for the integral of \(\sin^{n}x\) from 0 to \(\pi/2\), the reduction gives
\(W_{n} = \frac{n-1}{n}W_{n-2}\), with \(W_{0} = \pi/2\) and \(W_{1} = 1\). Then
\(W_{2} = \pi/4 \approx 0.7854\), \(W_{3} = 2/3\) and \(W_{4} = 3\pi/16\). The ratios
\(W_{n}/W_{n-1}\) multiply to Wallis's product for \(\pi\), which converges slowly because each
factor is close to 1.

The parity of the exponent decides which reduction to use.

## Theorem (Integrals of powers of sine and cosine)

For odd $n$, $\int \sin^n x\,dx$ is evaluated by substituting $u = \cos x$ and reducing to a polynomial. For even $n$, the power-reduction formulas lower the degree. In particular $\int_0^{\pi/2}\sin^2 x\,dx = \pi/4$ and $\int_0^{\pi/2}\sin^4 x\,dx = 3\pi/16$.

## Proof

When $n$ is odd, write $\sin^n x = \sin x(1 - \cos^2 x)^{(n-1)/2}$, and the substitution turns the integral into a polynomial in $\cos x$. When $n$ is even, apply $\sin^2 x = (1 - \cos 2x)/2$ repeatedly. The definite values follow by integrating the reduced expressions over $[0,\pi/2]$ and using $\int_0^{\pi/2}\cos(2kx)\,dx = 0$ for $k \ge 1$.

## Worked example

Compute $\int_0^{\pi/2}\sin^4 x\,dx$.

**Step 1.** $\sin^4 x = \left(\frac{1 - \cos 2x}{2}\right)^2 = \frac14 - \frac12\cos 2x + \frac14\cos^2 2x$.

**Step 2.** Replace $\cos^2 2x$ by $\frac{1 + \cos 4x}{2}$.

**Step 3.** Integrating over $[0,\pi/2]$ kills the cosine terms and gives $\frac14\cdot\frac{\pi}{2} + \frac18\cdot\frac{\pi}{2} = \frac{\pi}{8} + \frac{\pi}{16} = \frac{3\pi}{16}$.

**Answer.** The integral is $3\pi/16 \approx 0.589$.

**Check.** The integrand is at most $1$ on an interval of length $\pi/2 \approx 1.571$, and $0.589$ is a plausible fraction of that area.

### Counterexample

The substitution for odd powers does not apply to even ones, and forcing it produces a non-polynomial remainder. For $\sin^2 x$ the substitution $u = \cos x$ leaves $\int -\sqrt{1-u^2}\,du$, which is no simpler. The even case needs the reduction formula, and applying the odd-case method is a dead end rather than a mistake in arithmetic.
