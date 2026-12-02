# The Poisson kernel

The Poisson kernel solves the Dirichlet problem in the unit disk. It averages boundary values with a harmonic weight.

## Evaluate the kernel

At the centre the kernel is 1. At radius r and angle zero it is 1 plus r over 1 minus r. The kernel is positive and integrates to 1 over the circle.

## Integrate against a boundary value

The harmonic extension is the integral of the boundary value times the kernel. The integral runs over the boundary circle. A constant boundary value gives the same constant inside.

## Recover the boundary limit

As the interior point approaches a boundary point, the kernel concentrates at that point. The extension tends to the boundary value. This is the defining approximation property of an approximate identity.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (The Poisson kernel solves the Dirichlet problem on the disc)

For $0\le r<1$ let $P_r(\theta)=\dfrac{1-r^2}{1-2r\cos\theta+r^2}$. If $f$ is continuous on the unit circle, then
$$u(re^{i\theta})=\frac{1}{2\pi}\int_0^{2\pi}P_r(\theta-t)f(t)\,dt$$
is harmonic in the disc and $u(re^{i\theta})\to f(\theta)$ as $r\to1^{-}$.

## Proof

Write $z=re^{i\theta}$ and use $P_r(\theta-t)=\operatorname{Re}\dfrac{1+ze^{-it}}{1-ze^{-it}}$, which follows from $|1-ze^{-it}|^2=1-2r\cos(\theta-t)+r^2$. Then
$$u(z)=\operatorname{Re}\left[\frac{1}{2\pi}\int_0^{2\pi}\frac{1+ze^{-it}}{1-ze^{-it}}f(t)\,dt\right],$$
and the integrand is analytic in $z$ for $|z|<1$ because $|ze^{-it}|<1$, so $u$ is the real part of a holomorphic function and hence harmonic. For the boundary limit, split $f(t)=f(\theta)+[f(t)-f(\theta)]$. The first part integrates to $f(\theta)$ because $\frac{1}{2\pi}\int P_r=1$. For the second, continuity gives $|f(t)-f(\theta)|<\varepsilon$ when $|t-\theta|<\delta$, and outside that window $P_r(\theta-t)\to0$ uniformly as $r\to1$, so the contribution vanishes.

## Worked example

Take $f(t)=\cos t$ and compute $u$ at $r=\tfrac12$, $\theta=0$.

**Step 1.** Guess the answer from the boundary data: $\cos t=\operatorname{Re}e^{it}$, whose harmonic extension is $u(z)=\operatorname{Re}z$, so $u(\tfrac12)=\tfrac12$.

**Step 2.** Verify from the integral. With $\theta=0$,
$$u(re^{i0})=\frac{1}{2\pi}\int_0^{2\pi}P_r(t)\cos t\,dt=\operatorname{Re}\frac{1}{2\pi}\int_0^{2\pi}\frac{1+re^{-it}}{1-re^{-it}}\cos t\,dt.$$
The Fourier coefficient of $\cos t=e^{it}/2+e^{-it}/2$ picks out the $n=1$ term of the kernel's Laurent expansion $\frac{1+re^{-it}}{1-re^{-it}}=1+2\sum_{n\ge1}r^ne^{-int}$, giving $\operatorname{Re}(r)=r$.

**Step 3.** Evaluate at $r=\tfrac12$: $u=\tfrac12$.

**Answer.** $u(re^{i\theta})=r\cos\theta$, and at $r=\tfrac12$, $\theta=0$ the value is $\tfrac12$.

**Check.** $P_{1/2}(0)=\dfrac{1-\tfrac14}{1-1+\tfrac14}=\dfrac{3/4}{1/4}=3$ and $P_{1/2}(\pi)=\dfrac{3/4}{1+1+\tfrac14}=\dfrac{3/4}{9/4}=\tfrac13$; the weighted average of $\cos t$ under this kernel, tilted towards $t=0$ where $\cos t$ is largest, should be below the maximum 1 and above the mean 0, and $\tfrac12$ is.

### Common mistake

Using $P_r$ for the half-plane or the wrong sign in the denominator. The disc kernel is normalised so $\frac{1}{2\pi}\int_0^{2\pi}P_r(\theta-t)\,dt=1$; a formula that does not integrate to 1 cannot reproduce constant boundary data, which is the first check to run.
