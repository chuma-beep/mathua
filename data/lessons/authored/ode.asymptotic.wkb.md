# The WKB approximation

The WKB method approximates solutions of a slowly varying oscillator by an amplitude and a rapidly accumulating phase. The phase is the integral of the local wave number, and the amplitude follows from conservation of a flux.

## The ansatz

The solution is written as an exponential of a phase divided by a small parameter. Expanding the phase in powers of the parameter turns the differential equation into a sequence of algebraic relations.

## Eikonal and transport

The leading order gives the square of the phase derivative as the local coefficient. The next order gives a transport equation whose solution is an amplitude proportional to the inverse square root of that derivative.

## Breakdown at turning points

Where the local coefficient vanishes the two phase branches meet and the amplitude diverges. The approximation fails there and must be replaced by a local Airy analysis.

To check your understanding, write the exponential ansatz, solve the eikonal equation and find where the coefficient vanishes.

WKB is the semiclassical approximation, and its turning points are where the classical picture runs out.

## Theorem (the WKB approximation)

For $\varepsilon^2y''+Q(x)y=0$ with $Q>0$ and $C^2$, solutions behave like
$$y\approx Q(x)^{-1/4}\exp\Bigl(\pm\frac{i}{\varepsilon}\int^x\sqrt{Q(s)}\,ds\Bigr)\Bigl(1+O(\varepsilon)\Bigr),$$
valid wherever $Q$ stays away from zero.

## Proof

Put $y=\exp\bigl(\frac1\varepsilon\int S\bigr)$. Then $\varepsilon^2y''=(S'^2+\varepsilon S'')y$, so $S'^2+\varepsilon S''+Q=0$. Expand $S=S_0+\varepsilon S_1+\cdots$: at leading order $S_0'^2=-Q$, so $S_0=\pm i\int\sqrt Q$; at next order $2S_0'S_1'+S_0''=0$, so $S_1=-\tfrac12\log S_0'=-\tfrac14\log Q$. Combining gives the stated amplitude and phase; the remainder is controlled because $Q$ is bounded away from zero.

## Worked example

Solve $\varepsilon^2y''+y=0$ with $y(0)=1$, $y'(0)=0$.

**Step 1.** $Q=1$, so $\int\sqrt Q\,dx=x$ and $Q^{-1/4}=1$.

**Step 2.** The two solutions are $e^{\pm ix/\varepsilon}$, so $y=\cos(x/\varepsilon)$.

**Step 3.** The approximation is exact here because $Q$ is constant and the expansion terminates.

**Answer.** $y=\cos(x/\varepsilon)$.

**Check.** $y''=-\varepsilon^{-2}\cos(x/\varepsilon)$, so $\varepsilon^2y''+y=-\cos+\cos=0$.

### Common mistake

Using the formula across a turning point where $Q=0$; the amplitude $Q^{-1/4}$ blows up and the expansion fails, which is why Airy functions are needed there.
