# The Riemann curvature tensor

The Riemann tensor measures the failure of second covariant derivatives to commute.

## The commutator of covariant derivatives

Two covariant derivatives in opposite orders differ by a term involving the tensor.

The difference is linear in the field and in the directions, so it is a tensor. In flat space the commutator vanishes at every point.

For the plane in polar coordinates the commutator applied to \(\partial_\phi\) gives 0, even though the symbols are nonzero.

## The tensor in components

The components use derivatives of the symbols and products of symbols.

The pattern is a difference of derivatives plus a quadratic correction. The tensor is antisymmetric in its first two indices and its last two.

On the unit sphere the component with two \(\theta\) and two \(\phi\) indices is \(\sin^{2}\theta\), which at the equator is 1.

## A worked plane and sphere

The plane has nonzero symbols in polar coordinates but a vanishing tensor, since the derivative terms cancel the quadratic ones.

On the sphere the sectional curvature is 1 at the equator. The scalar curvature is twice that, so 2.

For a sphere of radius \(a\) the curvature falls as \(1/a^{2}\). These numbers record curvature without an embedding.

## Theorem (the curvature tensor measures the failure of covariant derivatives to commute)

With $R(X,Y)Z=\nabla_X\nabla_YZ-\nabla_Y\nabla_XZ-\nabla_{[X,Y]}Z$, in coordinates
$R^l{}_{ijk}=\partial_i\Gamma^l_{jk}-\partial_j\Gamma^l_{ik}
+\Gamma^l_{im}\Gamma^m_{jk}-\Gamma^l_{jm}\Gamma^m_{ik}$, and a metric is flat exactly when this
tensor vanishes.

## Proof

Compute the commutator on a coordinate basis, where $[\partial_i,\partial_j]=0$, and collect the
terms. Both the derivative of $\Gamma V$ and the product $\Gamma\Gamma V$ appear, giving the
displayed expression. If the tensor vanishes, parallel transport is path independent, which
defines a global frame of parallel fields and hence a flat metric.

## Worked example

Compute the curvature of the unit sphere and read off the Gauss curvature.

**Step 1.** From $\Gamma^\theta_{\phi\phi}=-\sin\theta\cos\theta$ and
$\Gamma^\phi_{\theta\phi}=\cot\theta$, take $R^\theta{}_{\phi\theta\phi}
=\partial_\theta\Gamma^\theta_{\phi\phi}-\partial_\phi\Gamma^\theta_{\theta\phi}
+\Gamma^\theta_{\theta m}\Gamma^m_{\phi\phi}-\Gamma^\theta_{\phi m}\Gamma^m_{\theta\phi}$.

**Step 2.** The derivative term is $\partial_\theta(-\sin\theta\cos\theta)
=\sin^2\theta-\cos^2\theta$, and the only surviving product is
$-\Gamma^\theta_{\phi\phi}\Gamma^\phi_{\theta\phi}
=+\sin\theta\cos\theta\cdot\cot\theta=\cos^2\theta$.

**Step 3.** Sum: $\sin^2\theta-\cos^2\theta+\cos^2\theta=\sin^2\theta$.

**Answer.** $R_{\theta\phi\theta\phi}=\sin^2\theta\,R^\theta{}_{\phi\theta\phi}=\sin^4\theta$ after
lowering, and the sectional curvature is $R_{\theta\phi\theta\phi}/\det g=\sin^4\theta/\sin^2\theta
=\sin^2\theta$; the Gauss curvature is $K=1$ for the unit sphere.

**Check.** $K=1$ matches the known value for a sphere of radius 1, and the total curvature
$\int K\,dS=\int\sin\theta\,d\theta\,d\phi=4\pi=2\pi\chi(S^2)$. Both agree.

### Common mistake

Assuming that because every Christoffel symbol can be killed at a point (normal coordinates) the
curvature must vanish. The symbols can be killed at a point, but their derivatives cannot, and the
curvature is built from those derivatives.
