# The Poisson equation

The Poisson equation prescribes the Laplacian of an unknown function. It models steady heat flow with sources, electrostatics and potential flow.

## The Laplacian

For a quadratic function, the Laplacian is constant. The coefficients determine the source strength. A positive Laplacian means a source and a negative Laplacian means a sink.

## A particular solution

For a constant source, a radial quadratic is a particular solution. In two dimensions, k times x squared plus y squared has Laplacian 4k. The coefficient k is one quarter of the source strength.

## Compatibility

On a closed surface, the total source must be balanced by the boundary flux. A Neumann problem needs the integral of the source plus the boundary data to vanish. This is the compatibility condition.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Poisson integral formula)

Let $f$ be continuous and $2\pi$-periodic. The function

$$u(re^{i\theta}) = \frac{1}{2\pi}\int_0^{2\pi} P_r(\theta - t) f(t)\,dt, \qquad P_r(\phi) = \frac{1 - r^2}{1 - 2r\cos\phi + r^2},$$

is harmonic in the open unit disc and $u(re^{i\theta}) \to f(\theta)$ as $r \to 1^-$. It is therefore the solution of the Dirichlet problem on the disc with boundary data $f$.

## Proof

For $r < 1$ write $P_r(\phi) = \operatorname{Re}\frac{1 + re^{i\phi}}{1 - re^{i\phi}}$. The integrand is then the real part of a function analytic in $re^{i\theta}$, so $u$ is harmonic by the harmonicity of analytic real parts. For the boundary limit, split $f(t) = f(\theta) + (f(t) - f(\theta))$; the first part integrates to $f(\theta)$ because $\frac{1}{2\pi}\int P_r = 1$, and the second tends to zero by uniform continuity of $f$ on a small arc together with the decay of $P_r$ away from $\phi = 0$.

## Worked example

Take $f(\theta) = \cos\theta$ and evaluate at $r = \tfrac12$, $\theta = 0$.

**Step 1.** The kernel is $P_{1/2}(\phi) = \frac{3/4}{5/4 - \cos\phi} = \frac{3}{5 - 4\cos\phi}$.

**Step 2.** The claimed answer from the harmonic extension $u = r\cos\theta$ is $u(\tfrac12, 0) = \tfrac12$.

**Step 3.** Verify independently: $\frac{1}{2\pi}\int_0^{2\pi}\frac{3\cos t}{5 - 4\cos t}\,dt = \frac{3}{2\pi}\int_0^{2\pi}\frac{\cos t}{5-4\cos t}\,dt$. Using $\int_0^{2\pi}\frac{\cos t}{a - b\cos t}dt = \frac{2\pi}{b}\left(\frac{a}{\sqrt{a^2-b^2}} - 1\right)$ with $a = 5$, $b = 4$, the bracket is $\frac{5}{3} - 1 = \frac{2}{3}$, giving $\frac{3}{2\pi}\cdot 2\pi\cdot\frac{1}{4}\cdot\frac{2}{3} = \frac12$.

**Answer.** $u(\tfrac12,0) = \tfrac12$, the same value the closed form predicts.

**Check.** At $r = 0$ the formula gives the mean of $\cos t$, which is zero, and indeed $u(0) = 0$.

### Common mistake

The kernel normalises to one, so a nonzero constant boundary data $f \equiv c$ gives $u \equiv c$ everywhere. Forgetting the normalisation produces an answer scaled by $2\pi$.
