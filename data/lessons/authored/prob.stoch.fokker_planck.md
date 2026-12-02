# The Fokker-Planck equation

The Fokker-Planck equation describes how the density of a diffusion evolves in time. It is the forward equation dual to the backward generator.

## The equation

The density satisfies \(\partial_t p=-\partial_x(b p)+\tfrac12\partial_{xx}(\sigma^2 p)\), with drift \(b\) and diffusion \(\sigma\).

## Interpretation

The first term transports probability with the drift and the second spreads it with the diffusion.

## Stationary case

Setting the time derivative to zero gives the invariant density, which for constant coefficients is Gaussian.

To check your understanding, write the drift term, read transport and drop the time derivative.

The forward equation moves densities, not paths.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Forward equation for the transition density)

Let \(X\) solve \(dX_t=b(t,X_t)\,dt+\sigma(t,X_t)\,dB_t\) and suppose the transition density \(p(t,x)\) exists and is smooth. Then
\[
\partial_t p(t,x)=-\partial_x\big(b(t,x)p(t,x)\big)+\tfrac12\partial_{xx}\big(\sigma^2(t,x)p(t,x)\big).
\]
The equation moves mass forward in time, which is why it is called the forward or Fokker-Planck equation.

## Proof

For a smooth test function \(\varphi\) with compact support, Ito's formula gives
\[
d\varphi(X_t)=\Big(b\varphi'(X_t)+\tfrac12\sigma^2\varphi''(X_t)\Big)dt+\sigma\varphi'(X_t)\,dB_t .
\]
Taking expectations removes the martingale term, so
\[
\frac{d}{dt}\mathbb{E}[\varphi(X_t)]=\mathbb{E}\big[b(t,X_t)\varphi'(X_t)+\tfrac12\sigma^2(t,X_t)\varphi''(X_t)\big].
\]
Write both sides as integrals against \(p(t,x)\) and integrate by parts twice on the right. The boundary terms vanish because \(\varphi\) has compact support, leaving
\[
\int \varphi(x)\,\partial_t p(t,x)\,dx=\int \varphi(x)\Big[-\partial_x(bp)+\tfrac12\partial_{xx}(\sigma^2p)\Big]dx .
\]
The identity holds for every such \(\varphi\), so the bracket equals \(\partial_t p\).

## Worked example

For the Ornstein-Uhlenbeck process \(dX_t=-\theta X_t\,dt+\sigma\,dB_t\), the stationary density solves \(0=\partial_x(\theta x p)+\tfrac12\sigma^2\partial_{xx}p\). Try \(p(x)=c\,e^{-x^2/(2v)}\). Then
\[
\partial_x(\theta xp)=\theta p-\frac{\theta x^2}{v}p,\qquad
\tfrac12\sigma^2\partial_{xx}p=\tfrac12\sigma^2\Big(\frac{x^2}{v^2}-\frac1v\Big)p .
\]
Collecting terms gives \(\theta-\sigma^2/(2v)=0\) for the constant part and \(-\theta/v+\sigma^2/(2v^2)=0\) for the \(x^2\) part, both satisfied when \(v=\sigma^2/(2\theta)\). With \(\theta=1\) and \(\sigma=2\), the stationary law is \(N(0,2)\).

**Answer.** The stationary density is \(N(0,\sigma^2/(2	heta))\), so with \(	heta=1\), \(\sigma=2\) it is \(N(0,2)\).

**Check.** The stationary variance \(2\) matches the direct computation: for \(dX=-X\,dt+2\,dB\), the variance obeys \(dv/dt=-2v+4\), whose fixed point is \(v=2\).

### Common mistake

The drift term is not \(\partial_x(bp)\) with the wrong sign. A positive drift pushes mass to the right, so \(\partial_t p\) must be negative where \(bp\) increases; writing \(+\partial_x(bp)\) reverses the flow.
