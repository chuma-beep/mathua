# Christoffel symbols

Christoffel symbols are the coordinate expressions for the derivative of basis vectors, measuring how the coordinate frame turns.

## The metric connection

The Levi-Civita connection is the unique connection that is torsion free and compatible with the metric. Compatibility says the inner product of transported vectors does not change.

Torsion freedom says the connection is symmetric in its two lower indices. Those conditions fix the symbols from the metric. In two dimensions 3 distinct symbols remain.

## The formula in coordinates

The symbols are half the inverse metric contracted with derivatives of the metric: one derivative of each of two entries minus one derivative of the third. The index pattern is what makes the connection metric compatible.

In polar coordinates the metric has entries 1 and \(r^{2}\). The nonvanishing symbols are \(-r\) for two \(\phi\) indices and \(1/r\) for one \(r\) and one \(\phi\). At \(r=2\) they are -2 and 0.5.

## A worked surface

On the unit sphere the metric is \(d\theta^{2}+\sin^{2}\theta\,d\phi^{2}\). The symbol with two \(\phi\) indices is \(-\sin\theta\cos\theta\). The mixed one is \(\cot\theta\).

At \(\theta=\pi/4\) the two values are -0.5 and 1. The first is minus the product of sine and cosine. The second is their ratio.

The symbols are not components of a tensor. They change with the coordinates through an extra term with a second derivative.

## Theorem (Christoffel symbols from the metric)

For a metric $g_{ij}$, the Levi-Civita connection coefficients are
$\Gamma^k_{ij}=\frac12g^{kl}\big(\partial_ig_{jl}+\partial_jg_{il}-\partial_lg_{ij}\big)$, and they
are symmetric in $i,j$.

## Proof

Impose metric compatibility $\nabla_kg_{ij}=0$, that is
$\partial_kg_{ij}=\Gamma^l_{ik}g_{lj}+\Gamma^l_{jk}g_{il}$, and torsion-freeness
$\Gamma^k_{ij}=\Gamma^k_{ji}$. Adding the compatibility equation with indices cycled and
subtracting the third gives
$\partial_ig_{jl}+\partial_jg_{il}-\partial_lg_{ij}=2\Gamma^m_{ij}g_{ml}$; multiplying by
$g^{lk}$ and summing produces the formula. Symmetry is immediate from the right-hand side.

## Worked example

Compute the Christoffel symbols of the plane in polar coordinates, $g=dr^2+r^2d\theta^2$.

**Step 1.** Nonzero metric derivatives: $\partial_rg_{\theta\theta}=2r$; all others vanish, and
$g^{rr}=1$, $g^{\theta\theta}=r^{-2}$.

**Step 2.** Use the formula with $(i,j)=(\theta,\theta)$, $k=r$:
$\Gamma^r_{\theta\theta}=\frac12g^{rr}\big(0+0-\partial_rg_{\theta\theta}\big) =\frac12(-2r)=-r$.

**Step 3.** With $(i,j)=(r,\theta)$, $k=\theta$:
$\Gamma^\theta_{r\theta}=\frac12g^{\theta\theta}\partial_rg_{\theta\theta} =\frac12r^{-2}(2r)=\frac1r$; by symmetry $\Gamma^\theta_{\theta r}=\frac1r$.

**Answer.** $\Gamma^r_{\theta\theta}=-r$ and $\Gamma^\theta_{r\theta}=\Gamma^\theta_{\theta r}=1/r$;
all other symbols vanish.

**Check.** The geodesic equation gives $\ddot r-r\dot\theta^2=0$ and
$\ddot\theta+\frac2r\dot r\dot\theta=0$; the second integrates to $r^2\dot\theta=\text{const}$,
which is conservation of angular momentum — correct for the plane.

### Common mistake

Forgetting that the symbols are not tensors: in Cartesian coordinates they all vanish, in polar
coordinates they do not, yet the plane is flat either way. Only the curvature built from them is
coordinate independent.
