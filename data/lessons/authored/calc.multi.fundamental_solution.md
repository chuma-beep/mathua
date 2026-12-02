# The fundamental solution

The fundamental solution of the Laplacian is the potential produced by a point source. Its singularity encodes the delta function on the right-hand side.

## The power law

In dimension n, the fundamental solution grows or decays like r to the power 2 minus n. In two dimensions it is logarithmic. The exponent is the only part that depends on dimension.

## Normalisation

A normalising constant makes the Laplacian equal the delta function rather than a multiple of it. The constant depends on the surface area of the unit sphere. It does not change the location of the singularity.

## Source flux

The flux of the fundamental solution through a small circle or sphere equals the source strength. This is the divergence theorem applied to a punctured domain. It identifies the coefficient of the delta function.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (fundamental solution of the Laplacian)

Let

$$\Phi(x) = \begin{cases} \frac{1}{2\pi}\log|x|, & n = 2,\\[2pt] -\frac{1}{4\pi|x|}, & n = 3.\end{cases}$$

Then $\Delta\Phi = \delta_0$ in the distributional sense: $\Phi$ is harmonic away from the origin and $\int_{\partial B(0,r)}\partial_\nu\Phi\,dS = 1$ for every $r > 0$.

## Proof

Away from the origin both formulas are harmonic by direct differentiation, so the only possible contribution is at $0$. Integrate $\Delta\Phi$ over a ball $B(0,r)$: by the divergence theorem the integral equals the flux of $\nabla\Phi$ through the sphere. In three dimensions $\nabla\Phi = \frac{1}{4\pi|x|^2}\hat{x}$ (the sign convention chosen makes $\Phi$ negative and the flux positive), and the flux is $\frac{1}{4\pi r^2}\cdot 4\pi r^2 = 1$. In two dimensions $\nabla\Phi = \frac{1}{2\pi r}\hat{x}$ and the flux is $\frac{1}{2\pi r}\cdot 2\pi r = 1$. The value is independent of $r$ and equals $1$, which is the defining property of $\delta_0$.

## Worked example

In three dimensions let $u = \Phi$ and compute the flux through the sphere of radius $2$ centred at the origin.

**Step 1.** On that sphere $|x| = 2$ and $\hat{x} = x/|x|$.

**Step 2.** Normal derivative: $\partial_\nu\Phi = \frac{1}{4\pi\cdot 4} = \frac{1}{16\pi}$.

**Step 3.** Multiply by the area $4\pi\cdot 4 = 16\pi$.

**Answer.** The flux is $1$, as the theorem requires, and the same computation at radius $r$ gives $1$ for every $r$.

**Check.** The potential of a unit point charge in electrostatics is exactly $-4\pi\Phi = 1/|x|$, whose flux is $1$; the identity here is the same statement with a sign convention.

### Common mistake

In two dimensions the denominator carries $2\pi$, not $4\pi$, and the profile is a logarithm rather than a reciprocal. Reusing the three-dimensional constant in the plane gives a flux of $\tfrac12$ and a Green's function that is off by a factor of two.
