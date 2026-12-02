# Stokes' theorem on manifolds

Stokes' theorem on manifolds says the integral of an exact form over a region equals the integral over its boundary.

## The boundary operator

The boundary of a region is a manifold of one lower dimension, which inherits an orientation.

The region lies to the left of the boundary direction. The boundary of a boundary is empty. That fact, written \(\partial\partial=0\), matches \(d^{2}=0\) for the derivative.

The unit disk has the unit circle as its boundary. The circle itself has empty boundary.

## The general statement

The integral of \(d\omega\) over a region equals the integral of \(\omega\) over its boundary.

Nothing else is needed: no metric, no coordinates and no special shape. Green's theorem, the divergence theorem and the classical Stokes theorem all follow by choosing the degree.

On the unit disk the form \(-y\,dx+x\,dy\) has derivative \(2\,dx\wedge dy\), so both sides give \(2\pi\).

## A worked boundary integral

Take the unit square and the one-form \(\omega=x\,dy\), whose derivative is \(dx\wedge dy\).

The integral of the derivative over the square is 1. On the boundary only the right edge contributes, where \(x\) is 1 and \(y\) runs from 0 to 1.

The other three edges give nothing, since on them \(dy\) vanishes or \(x\) does. A boundary computation has replaced an area computation.

## Theorem (Stokes on a manifold with boundary)

Let $M$ be a compact oriented smooth $k$-manifold with boundary and let $\omega$ be a smooth $(k-1)$-form on $M$. Then

$$\int_M d\omega = \int_{\partial M} \omega,$$

where $\partial M$ carries the boundary orientation fixed by "outward normal first". In $\mathbb{R}^3$ this single statement specialises to Green's theorem on a plane region, Stokes' theorem on an oriented surface with boundary curve and the divergence theorem on a solid with boundary surface.

## Proof sketch

Choose a finite cover by oriented charts and a partition of unity subordinate to it; it suffices to prove the identity for a form supported in one chart, identified with the half-space $\{x_k \ge 0\}$. Write $\omega = \sum_j f_j\, dx^1 \wedge \cdots \wedge \widehat{dx^j} \wedge \cdots \wedge dx^k$. Each summand contributes $\pm \partial_j f_j\, dx^1\wedge\cdots\wedge dx^k$. Fubini turns the integral over the half-space into an iterated integral. For $j < k$ the inner integral runs over a full line and the fundamental theorem of calculus gives zero. For $j = k$ the inner integral runs over $x_k \ge 0$ and produces $-f_k$ on the face $x_k = 0$, which is exactly the boundary integral. Summing gives the result.

## Worked example

Let $M$ be the upper unit hemisphere $x^2 + y^2 + z^2 = 1$, $z \ge 0$, oriented by the outward normal, and let $\omega = x\, dy$, a $1$-form on $M$.

**Step 1.** Compute $d\omega = dx \wedge dy$. Integrating a $2$-form over a surface uses the oriented area, and $dx\wedge dy$ measures the signed projection onto the $xy$-plane, so $\int_M d\omega$ is the signed area of the projection, the unit disc.

**Step 2.** The projection is one-to-one on the open hemisphere, so $\int_M dx\wedge dy = \pi$.

**Step 3.** The boundary is the unit circle traversed counterclockwise, as the outward normal of the hemisphere requires. Parametrise $\gamma(t) = (\cos t, \sin t, 0)$ and compute $\int_{\partial M} x\, dy = \int_0^{2\pi} \cos^2 t\, dt = \pi$.

**Answer.** Both sides equal $\pi$.

**Check.** The same computation with the closed unit disc in place of the hemisphere gives $\pi$ as well, because the projection has the same signed area; this is the consistency Stokes requires between a surface and its flat projection when the form only involves $x$ and $y$.

### Common mistake

Measuring a $3$-form on a $2$-dimensional surface. On a surface there is no nonzero $3$-form, so an expression such as $3\,dx\wedge dy\wedge dz$ cannot be the $d\omega$ of a form restricted to it; the correct $d\omega$ has degree one less than the dimension of $M$.
