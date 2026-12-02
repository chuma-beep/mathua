# The Spring-Mass System

**Spring-mass equation:** An undamped mass on a spring satisfies $m y'' + k y = 0$, or $y'' + \omega^2 y = 0$ with $\omega = \sqrt{k/m}$. The solution is $y = A\cos(\omega t) + B\sin(\omega t)$, with $A = y(0)$ and $B = y'(0)/\omega$.

## Frequency from the equation

The coefficient $\omega^2$ is the square of the natural frequency: a stiffer spring or a lighter mass raises $\omega$ and speeds up the oscillation. The amplitude and phase are set by the initial displacement and velocity, not by the equation alone.

## Worked: an undamped oscillation

1. For $y'' + 4y = 0$ with $y(0)=0$ and $y'(0)=2$, $\omega = 2$ and $y = \sin(2t)$.
2. Then $y(\pi/4) = \sin(\pi/2) = 1$.
3. For $y'' + 9y = 0$ with $y(0)=1$ and $y'(0)=0$, $y = \cos(3t)$, so $y(\pi/6) = 0$.

## Damping and forcing

Adding a damping term gives $y'' + 2\zeta\omega y' + \omega^2 y = 0$: underdamped for $\zeta < 1$, critically damped at $\zeta = 1$, overdamped above it. A forcing term adds a particular solution, and when the forcing frequency matches $\omega$ the amplitude grows linearly, which is resonance.

## Theorem (damped spring regimes)

For $m x''+cx'+kx=0$ with damping ratio $\zeta=\frac{c}{2\sqrt{km}}$: overdamped ($\zeta>1$) gives two real negative roots, critically damped ($\zeta=1$) gives a repeated root with $(A+Bt)e^{rt}$, underdamped ($\zeta<1$) gives decaying oscillation $e^{-\zeta\omega_n t}(A\cos\omega_dt+B\sin\omega_dt)$ with $\omega_d=\omega_n\sqrt{1-\zeta^2}$. All solutions decay to zero when $c>0$.

## Proof

The characteristic roots are $\frac{-c\pm\sqrt{c^2-4km}}{2m}$, and the sign of the discriminant is the sign of $\zeta^2-1$, which separates the three cases. When $c>0$ every root has negative real part, so each exponential factor decays; in the critical case the factor $t$ is beaten by $e^{rt}$ because $r<0$.

## Worked example

Take $m=1$, $c=2$, $k=5$, $x(0)=1$, $x'(0)=0$.

**Step 1.** $\omega_n=\sqrt5$, $\zeta=2/(2\sqrt5)=0.447<1$: underdamped.

**Step 2.** Roots $-1\pm2i$, so $x=e^{-t}(A\cos2t+B\sin2t)$.

**Step 3.** $x(0)=A=1$; $x'(0)=-A+2B=0$ gives $B=\tfrac12$.

**Answer.** $x=e^{-t}(\cos2t+\tfrac12\sin2t)$, decaying with pseudo-period $\pi$.

**Check.** $x(0)=1$ and $x'(0)=(-1+0)+2(\tfrac12)=0$, and both roots have real part $-1$.

### Common mistake

Calling any oscillation "resonance" or assuming critical damping gives the fastest decay of displacement rather than the fastest non-oscillating return.
