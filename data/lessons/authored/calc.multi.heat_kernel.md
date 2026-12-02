# The heat kernel on the real line

The heat kernel is the temperature profile produced by a unit of heat released at a single point.

## The heat equation

The heat equation is \(u_{t}=u_{xx}\) for a rod with unit diffusivity.

The rate of change of temperature at a point equals the curvature of the profile there. A hot spot has negative curvature, so it cools while its neighbours warm.

The profile \(\sin x\) decays as \(e^{-t}\sin x\), so at \(t=\ln 2\) its amplitude has halved.

## The Gaussian kernel

The kernel is \(K(t,x)=\frac{1}{\sqrt{4\pi t}}e^{-x^{2}/(4t)}\) for positive time.

Its integral over the line is 1 for every time, so the total heat is conserved. Its width grows like the square root of time.

At \(t=1\) and \(x=0\) the value is \(1/\sqrt{4\pi}\), about 0.2821. At \(x=2\) the factor \(e^{-1}\) appears and the value is about 0.1037.

## The convolution formula

The solution with initial data \(f\) is \(u(t,x)=\int K(t,x-y)f(y)\,dy\).

The kernel slides across the data and averages it with a Gaussian weight. For \(f(y)=y^{2}\) the result is \(x^{2}+2t\).

At \(t=1\) and \(x=2\) that gives 6. The derivatives \(u_{t}=2\) and \(u_{xx}=2\) agree.

The kernel is also a limit, since the Gaussian narrows to a point as time falls to zero.

## Theorem (the heat kernel solves the Cauchy problem)

Let $K_t(x)=\frac{1}{\sqrt{4\pi t}}e^{-x^2/(4t)}$ for $t>0$. Then $\int_{\mathbb{R}}K_t=1$, $K_t>0$, $\partial_tK_t=\partial_{xx}K_t$, and $K_t*K_s=K_{t+s}$. For bounded continuous initial data $f$, $u(x,t)=(K_t*f)(x)$ satisfies $u_t=u_{xx}$ on $t>0$ and $u(x,t)\to f(x)$ as $t\downarrow0$.

## Proof

The Gaussian integral $\int e^{-x^2/(4t)}dx=\sqrt{4\pi t}$ gives the normalisation. Differentiating $K_t$ gives $\partial_tK_t=\left(-\frac{1}{2t}+\frac{x^2}{4t^2}\right)K_t$ and $\partial_{xx}K_t=\left(-\frac{1}{2t}+\frac{x^2}{4t^2}\right)K_t$, so the two agree. For the semigroup, $\int K_s(y)K_t(x-y)dy$ is a Gaussian integral whose exponent completes the square to $-(x-z)^2/(4(s+t))$ after the substitution $z=y\,(s+t)/s$; the prefactor multiplies to $1/\sqrt{4\pi(s+t)}$. Convergence to $f$ follows because $K_t$ is an approximate identity: its mass concentrates at $0$ as $t\downarrow0$.

## Worked example

Compute $u(0,1)$ when $f=\mathbf{1}_{[-1,1]}$.

**Step 1.** $u(0,1)=\int_{-1}^{1}\frac{1}{\sqrt{4\pi}}e^{-y^2/4}dy$.

**Step 2.** Substitute $y=2s$, $dy=2ds$, giving $\frac{2}{\sqrt{4\pi}}\int_{-1/2}^{1/2}e^{-s^2}ds=\frac{1}{\sqrt{\pi}}\int_{-1/2}^{1/2}e^{-s^2}ds$.

**Step 3.** With $\int_0^{1/2}e^{-s^2}ds\approx0.4613$, the value is $\frac{2(0.4613)}{\sqrt{\pi}}\approx\frac{0.9226}{1.77245}\approx0.5205$.

**Answer.** $u(0,1)\approx0.5205$, already close to the initial value $1$ but visibly diffused.

**Check.** As $t\to0$ the same formula tends to $1$; at $t=1$ some heat has left $[-1,1]$, so a value strictly between $0$ and $1$ is the only sensible answer.

### Common mistake

Applying the heat kernel on a bounded interval. $K_t$ is the kernel for the whole line; on $[0,1]$ with Dirichlet ends the correct kernel is a periodic sum of Gaussians (the method of images), and using $K_t$ alone ignores the heat reflected back from the boundary.
