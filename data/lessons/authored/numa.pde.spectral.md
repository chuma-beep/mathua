# Spectral methods

Spectral methods represent the solution in a global basis of smooth functions. For smooth data the error falls faster than any power of the grid spacing.

## Global basis

Fourier modes suit periodic problems; Chebyshev polynomials suit bounded intervals. The coefficients are computed by a transform.

## Convergence

The error decays exponentially when the solution is analytic. A discontinuity destroys the rate and produces Gibbs oscillations.

## Cost

A transform costs \(O(N\log N)\) with the FFT, and a derivative is a diagonal multiplication in coefficient space. The dense operator is never formed.

To check your understanding, choose Fourier modes, state exponential decay and use the FFT.

Spectral accuracy is a reward for smoothness and is withdrawn without warning.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (spectral methods converge faster than any power of h)

For a smooth periodic function the Fourier collocation derivative has error decaying faster than any power of $N^{-1}$; for an analytic function with a strip of width $\delta$ the error is $O(e^{-cN\delta})$, so a few dozen modes can beat thousands of grid points.

## Proof

The Fourier coefficients of an analytic periodic function decay like $e^{-\delta|k|}$ because the function extends holomorphically into a strip. Differentiating multiplies coefficient $k$ by $ik$, and truncating at $|k|\le N/2$ leaves a tail bounded by a geometric series dominated by $e^{-\delta N/2}$. For a non-smooth function the coefficients decay only algebraically and the advantage disappears.

## Worked example

**Step 1.** Differentiate $\sin(5x)$ on $[0,2\pi]$ with $N=16$ modes.
**Step 2.** The function has only one nonzero mode, so the derivative is exact to machine precision.
**Step 3.** A second-order finite difference with 16 points gives a relative error of about $5^2h^2/6=0.0114$ with $h=0.3927$.

**Answer.** exact for the spectral method, $1.1\times10^{-2}$ for finite differences.

**Check.** For $\sin(5x)$ the Fourier series terminates, so truncation error is zero; increasing $N$ cannot improve on exact.

### Common mistake

applying a spectral method to a discontinuous initial condition; the Gibbs oscillation then limits the accuracy to first order in the jump.
