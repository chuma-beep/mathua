# Covariant derivatives

A covariant derivative differentiates a vector field along a direction while respecting the geometry.

## Differentiating along a curve

Along a curve the covariant derivative adds a correction to each component, built from the Christoffel symbol, the velocity and the field.

The extra term compensates for the turning of the basis. A field that looks constant in components may still be changing.

In polar coordinates the field \(\partial_\phi\) differentiated along itself gives \(-r\,\partial_r\), so at \(r=3\) the correction is -3.

## The covariant derivative in coordinates

For each direction the derivative of a component gains a term with the symbols and the components.

On a vector field the symbols act on one index. On a one-form they enter with the opposite sign. The result is a tensor.

On the unit sphere the correction to \(\partial_\phi\) in the \(\phi\) direction has radial part \(-\sin\theta\cos\theta\), which at \(\theta=\pi/4\) is -0.5.

## Parallel transport

A field is parallel transported when its covariant derivative along the curve vanishes.

On a plane this reproduces the constant fields. On the unit sphere transport around a latitude circle at colatitude \(\theta\) rotates the field by \(2\pi(1-\cos\theta)\).

At \(\theta=\pi/3\) the rotation is \(\pi\), a half turn. That rotation is the holonomy, which vanishes on a flat space.

## Theorem (the covariant derivative of a vector field)

For $V=V^k\partial_k$, $\nabla_iV^k=\partial_iV^k+\Gamma^k_{ij}V^j$, and this is the unique
derivative that is linear, Leibniz, torsion free and metric compatible.

## Proof

Uniqueness: expand $\nabla_i(V^j\partial_j)$ by Leibniz and linearity to get the displayed formula
with some coefficients $\Gamma$. Metric compatibility $\nabla_ig_{jk}=0$ and torsion-freeness
determine those coefficients as the Christoffel symbols, exactly as in the derivation of the
Christoffel formula, so no other choice works.

## Worked example

Take the unit sphere with $g=d\theta^2+\sin^2\theta\,d\phi^2$ and differentiate $\partial_\phi$
along $\partial_\theta$.

**Step 1.** $\Gamma^\theta_{\phi\phi}=-\sin\theta\cos\theta$ and
$\Gamma^\phi_{\theta\phi}=\cot\theta$; all others vanish.

**Step 2.** With $V=\partial_\phi$, so $V^\phi=1$ and $V^\theta=0$:
$\nabla_\theta V^\theta=\partial_\theta0+\Gamma^\theta_{\theta j}V^j=0$.

**Step 3.** $\nabla_\theta V^\phi=\partial_\theta1+\Gamma^\phi_{\theta\phi}\cdot1=\cot\theta$.

**Answer.** $\nabla_{\partial_\theta}\partial_\phi=\cot\theta\,\partial_\phi$. Along the equator
$\theta=\pi/2$ this vanishes, so $\partial_\phi$ is parallel there; off the equator it does not.

**Check.** A great circle at fixed $\phi$ has tangent $\partial_\theta$, and
$\nabla_{\partial_\theta}\partial_\theta=0$, consistent with meridians being geodesics.

### Common mistake

Using partial derivatives and concluding that constant components mean a parallel field. On a
curved manifold the components can be constant while the vector turns; the connection term is what
detects it.
