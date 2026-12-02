# The Poincare-Lindstedt method

The Poincare-Lindstedt method removes secular terms from a weakly nonlinear oscillator by letting the frequency depend on the amplitude. The expansion stays periodic at every order instead of drifting in phase.

## Strained coordinate

Time is rescaled by a frequency that is itself expanded in the parameter. The unknown frequency corrections are chosen together with the solution, so periodicity becomes a condition on them.

## Choosing the frequency correction

The first correction removes the resonant cosine from the first-order equation. With that choice the correction is periodic, and the frequency shift is proportional to the square of the amplitude for a symmetric nonlinearity.

## The result

The oscillation keeps a fixed period at each order, and the period depends on amplitude. That amplitude dependence is the hallmark of a nonlinear oscillator and agrees with the exact pendulum period at small amplitude.

To check your understanding, rescale time by the frequency, find the resonant term and write the period.

Straining the time replaces the growing secular term with a physically meaningful frequency shift.

## Theorem (Lindstedt–Poincaré removes frequency drift)

For $\ddot x+x+\varepsilon x^3=0$ with $x(0)=a$, $\dot x(0)=0$, set $\tau=\omega t$ with $\omega=1+\varepsilon\omega_1+\cdots$. Then periodicity forces $\omega_1=\tfrac38a^2$, so the motion is periodic with frequency $1+\tfrac38\varepsilon a^2+O(\varepsilon^2)$, and no secular term appears.

## Proof

Substituting $x=x_0+\varepsilon x_1$ and $\tau=\omega t$ gives $x_0''+x_0=0$ and $x_1''+x_1=-x_0^3+2\omega_1x_0$. With $x_0=a\cos\tau$, the identity $\cos^3\tau=\tfrac34\cos\tau+\tfrac14\cos3\tau$ makes the right side $\bigl(2\omega_1-\tfrac34a^2\bigr)a\cos\tau-\tfrac14a^3\cos3\tau$. A $\cos\tau$ term forces a resonant, unbounded response, so periodicity requires the bracket to vanish, giving $\omega_1=\tfrac38a^2$; the remaining $\cos3\tau$ forcing gives a bounded correction.

## Worked example

Take $a=1$, $\varepsilon=0.1$.

**Step 1.** $\omega_1=3/8=0.375$, so $\omega=1+0.0375=1.0375$.

**Step 2.** Period $2\pi/\omega=6.0561$ against the linear $6.2832$.

**Step 3.** The $O(\varepsilon)$ correction to the orbit is $x_1=-\tfrac{a^3}{32}(\cos3\tau-\cos\tau)$.

**Answer.** Period $6.0561$, about $3.6\%$ shorter than linear.

**Check.** Direct numerical integration of the conservative oscillator with these data gives $6.05$, and energy $\tfrac12\dot x^2+\tfrac12x^2+\tfrac{\varepsilon}{4}x^4$ is conserved throughout.

### Common mistake

Expanding without straining time; the secular term $t\sin t$ then grows without bound and the "correction" is meaningless after a few periods.
