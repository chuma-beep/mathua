# Averaging

Averaging replaces a rapidly oscillating vector field by its mean over one period. The averaged system is autonomous, and its equilibria and stability describe the slow drift of the original.

## The averaged field

The right-hand side is integrated over one period of the fast oscillation while the slow variable is held fixed. The result depends only on the slow variable and defines an autonomous system.

## The error estimate

The true trajectory and the averaged trajectory stay within a distance of order the parameter over times of order one over the parameter. Beyond that time the two can separate, so the approximation is valid on a long but finite window.

## Use

Fixed points of the averaged system are periodic or quasi-periodic states of the original. Their stability decides whether an oscillation is captured into resonance, and the averaged phase equation describes the approach.

To check your understanding, hold the slow variable fixed, compare the two trajectories and find the averaged fixed point.

Averaging is the rigorous version of the multiple-scales idea, and it turns a non-autonomous problem into an autonomous one.

## Theorem (the averaged equation)

For $\ddot x+x+\varepsilon f(x,\dot x)=0$ with $f$ smooth, write $x=a\cos(t+\phi)$. Then to first order in $\varepsilon$ the amplitude and phase satisfy
$$\dot a=-\frac{\varepsilon}{2\pi}\int_0^{2\pi}f(a\cos\theta,-a\sin\theta)\sin\theta\,d\theta,\qquad \dot\phi=-\frac{\varepsilon}{2\pi a}\int_0^{2\pi}f(\cdot)\cos\theta\,d\theta,$$
errors $O(\varepsilon^2)$ uniformly for $t\le1/\varepsilon$.

## Proof

Variation of parameters gives exact equations for $a,\phi$ whose right sides are $2\pi$-periodic in the fast phase. Averaging them over one period and applying the averaging theorem (the difference between the averaged and true solutions is $O(\varepsilon)$ on times $1/\varepsilon$) yields the stated integrals; the key estimate is that the oscillatory remainder integrates to $O(\varepsilon)$ because its mean is subtracted.

## Worked example

Take $\ddot x+x+\varepsilon x^3=0$ with $x(0)=1$, $\dot x(0)=0$.

**Step 1.** $f=x^3$, so $\dot a=-\frac{\varepsilon}{2\pi}\int a^3\cos^3\theta\sin\theta\,d\theta=0$: the amplitude is constant to this order.

**Step 2.** $\dot\phi=-\frac{\varepsilon}{2\pi a}\int a^3\cos^4\theta\,d\theta=-\frac{\varepsilon a^2}{2\pi}\cdot\frac{3\pi}{4}=-\frac{3\varepsilon a^2}{8}$.

**Step 3.** With $\varepsilon=0.1$, $a=1$: frequency $1+\frac{3(0.1)}{8}=1.0375$, period $6.056$ against $2\pi$.

**Answer.** $x\approx\cos(1.0375\,t)$ to first order.

**Check.** The Lindstedt expansion of the same problem gives $\omega=1+3\varepsilon a^2/8$, the same correction with the opposite sign convention for $\phi$, as it must.

### Common mistake

Averaging the solution instead of the equation, or forgetting that a nonzero mean of the right side would produce drift of order $t$.
