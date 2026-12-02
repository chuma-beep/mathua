# The method of multiple scales

The method of multiple scales introduces slow times beside the fast time so that secular terms can be absorbed rather than growing without bound. It turns a weakly nonlinear oscillation into a slow amplitude equation.

## Slow times

The solution is allowed to depend on the fast time and on one or more slow times scaled by powers of the parameter. The ordinary derivative becomes a sum of partial derivatives with respect to each time.

## Removing secular terms

At each order the equation is a forced oscillator. A forcing at the natural frequency produces a response that grows linearly in time, and setting that resonant coefficient to zero is the solvability condition.

## The amplitude equation

The solvability conditions are a first-order system for the amplitude and phase on the slow time. Its solutions describe how the oscillation grows, decays, or shifts frequency over long times.

To check your understanding, introduce the slow time, identify the resonant forcing and collect the conditions.

Multiple scales is the systematic way to derive an amplitude equation, and the secular terms are the bookkeeping that makes it work.

## Theorem (removing secular terms)

For $y''+2\varepsilon y'+y=0$, the two-timing ansatz $y=y_0(t,T)+\varepsilon y_1(t,T)$ with fast $t$ and slow $T=\varepsilon t$ removes the resonant forcing of the $O(\varepsilon)$ problem precisely when the secular coefficient vanishes, giving $y=e^{-\varepsilon t}\cos t+O(\varepsilon^2)$ uniformly for $t\le1/\varepsilon$.

## Proof

At $O(1)$, $y_0=A(T)\cos t+B(T)\sin t$. At $O(\varepsilon)$, the equation is $y_1''+y_1=-2y_{0,tT}-2y_{0,t}$, whose right side contains $\cos t$ and $\sin t$ with coefficients $2A'+2A$ and $2B'+2B$. A resonant forcing makes $y_1$ grow like $t$, so uniformity requires $A'=-A$ and $B'=-B$; then $A=A_0e^{-T}$ and $y_0=e^{-\varepsilon t}(A_0\cos t+B_0\sin t)$, and $y_1$ stays bounded.

## Worked example

Take $y(0)=1$, $y'(0)=0$, $\varepsilon=0.1$, ask for $y(10)$.

**Step 1.** $A_0=1$, $B_0=0$, so $y\approx e^{-0.1t}\cos t$.

**Step 2.** At $t=10$: envelope $e^{-1}=0.36788$, phase $\cos10=-0.83907$.

**Step 3.** Product: $y\approx-0.30868$.

**Answer.** $y(10)\approx-0.3087$, versus the undamped $\cos10=-0.8391$.

**Check.** The exact solution is $e^{-\varepsilon t}(\cos\omega t+\tfrac{\varepsilon}{\omega}\sin\omega t)$ with $\omega=\sqrt{1-\varepsilon^2}=0.99499$, giving $-0.30854$; the difference is $O(\varepsilon^2)$.

### Common mistake

Using the one-timing expansion $e^{-t}+\varepsilon(\ldots)$, which predicts no damping at all and fails badly by $t=10$.
