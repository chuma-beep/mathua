# Heaviside Steps and Impulses

**Unit step:** $H(t-a)$ is 0 for $t < a$ and 1 for $t \ge a$. Its distributional derivative is the Dirac delta $\delta(t-a)$, a spike at $a$ with total integral 1. Both model inputs that switch on or strike at a definite time.

## Switches and spikes

The step models a voltage turned on, a force applied from time $a$, or a valve opened. The delta models an instantaneous blow, such as a hammer strike or a very short pulse. Ordinary functions cannot represent the delta, so the Laplace transform handles it as a distribution.

## Worked: transforms of the step and delta

1. $\mathcal{L}\{H(t-a)\} = e^{-as}/s$, by the time-shift rule.
2. $\mathcal{L}\{\delta(t-a)\} = e^{-as}$, because the delta samples the kernel at $t = a$.
3. The delta at 0 transforms to 1, the constant function in the $s$-domain.

## Why distributions are needed

The delta is not a function in the ordinary sense: it is zero everywhere except at one point, yet its integral is 1. Treating it as a limit of narrow tall pulses makes the formulas correct, and the Laplace transform turns convolution with a delta into multiplication by $e^{-as}$. This is why the impulse response and the transfer function are the same object.

## Theorem (the second shifting theorem)

For the Heaviside unit step $u(t-a)$,
$$\mathcal L\{u(t-a)f(t-a)\}=e^{-as}F(s).$$

## Proof

$\int_0^\infty e^{-st}u(t-a)f(t-a)\,dt=\int_a^\infty e^{-st}f(t-a)\,dt$. Substituting $\tau=t-a$ gives $e^{-as}\int_0^\infty e^{-s\tau}f(\tau)\,d\tau=e^{-as}F(s)$, the factor $e^{-as}$ being constant with respect to $\tau$.

## Worked example

Transform the pulse $f(t)=u(t-2)-u(t-4)$.

**Step 1.** By linearity and the theorem with $f\equiv1$, $F=\frac{e^{-2s}}{s}-\frac{e^{-4s}}{s}$.

**Step 2.** The pulse is 1 on $[2,4)$ and 0 elsewhere, so this is the transform of a rectangular window.

**Answer.** $F(s)=\dfrac{e^{-2s}-e^{-4s}}{s}$.

**Check.** Setting $s\to0$ after multiplying by $s$ gives $\lim sF=0=f(0^+)$, and the width times height argument gives area 2 for the integral.

### Common mistake

Writing $\mathcal L\{u(t-a)f(t)\}=e^{-as}F(s)$. The shift must move $f$ as well: only $u(t-a)f(t-a)$ obeys the theorem, and shifting one factor but not the other is the usual error.
