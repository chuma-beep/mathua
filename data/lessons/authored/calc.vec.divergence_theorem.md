# The divergence theorem

## Flux out of a closed surface

The divergence theorem turns the total flux through a closed surface into a volume integral of the divergence:

\[\iint_S \mathbf{F} \cdot d\mathbf{S} = \iiint_V \nabla \cdot \mathbf{F}\,dV.\]

It is the three-dimensional counterpart of Green's theorem, and the two are the same statement read on a surface and in a plane.

## A box

For a linear field \((x, 2y, 3z)\) the divergence is \(1 + 2 + 3 = 6\), a constant. Over a box with sides 2, 3 and 4 the volume is 24, so the flux is \(6 \times 24 = 144\).

A constant divergence makes the volume integral a product, which is why the theorem is worth using on a linear field even when each face could be done separately.

## What the theorem says

The divergence at a point is the flux per unit volume out of a small box around it, so summing over the whole solid counts the interior contributions twice, once in and once out, and they cancel. Only the boundary survives, which is the theorem.

The same cancellation appears whenever a derivative is integrated: the interior disappears and the answer lives on the edge.

## Theorem (divergence theorem)

Let $V$ be a compact solid with piecewise smooth boundary $\partial V$ oriented by the outward unit normal $n$, and let $F$ be $C^1$ on a neighbourhood of $V$. Then
$$\iint_{\partial V}F\cdot n\,dS=\iiint_V\nabla\cdot F\,dV.$$

## Proof

Partition $V$ into small boxes. On each box, the flux through the six faces equals $\nabla\cdot F$ at an interior point times the volume, plus an error that is $o(\text{volume})$ uniformly on a fine grid (the mean value theorem applied to each face pair). Summing over the partition, fluxes through shared faces cancel because the two outward normals are opposite; only boundary faces survive. Passing to the limit over a sequence of partitions whose mesh tends to zero gives the identity, since the error sum vanishes and the Riemann sums converge to the volume integral.

## Worked example

Let $F(x,y,z)=(x,y,z)$ and $V$ the unit ball.

**Step 1.** $\nabla\cdot F=1+1+1=3$.

**Step 2.** $\iiint_V 3\,dV=3\cdot\frac{4\pi}{3}=4\pi$.

**Step 3.** On $\partial V$ the outward normal is $n=(x,y,z)$, so $F\cdot n=x^2+y^2+z^2=1$.

**Step 4.** The surface integral is the area of the sphere, $4\pi$.

**Answer.** Both sides equal $4\pi$.

**Check.** The field is radial with unit flux density, so the flux must equal the surface area.

### Common mistake

Using the inward normal. The theorem is stated with the outward normal; the inward choice changes the sign of the surface side only.
