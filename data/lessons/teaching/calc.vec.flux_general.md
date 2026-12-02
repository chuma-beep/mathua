# General Flux Integrals

**Flux integral:** the integral of the normal component of a vector field over an oriented surface, measuring the total flow through the surface.

## Normal components

The flux of a vector field through a surface is the integral over the surface of the component of the field normal to the surface, per unit area. Only the part of the field perpendicular to the surface carries through it, so the flux is the field dotted with the unit normal, integrated with the surface element. The orientation, the choice of which way the normal points, is part of the data: reversing it reverses the sign of the flux, and a closed surface is conventionally oriented outward.

## Constant fields and flat surfaces

For a constant field and a flat surface the normal is the same everywhere, so the dot product with the field is a constant and the flux is that constant times the area. Only the field component along the normal matters, and the components parallel to the surface contribute nothing because they lie along it. This is the simplest case of the flux integral and the one that gives the intuition for the general formula, in which the normal varies and the field may vary with position.

## The divergence theorem

The divergence theorem turns the flux of a field through a closed surface into the integral of its divergence over the enclosed solid, which is often easier. When the divergence is zero the field is solenoidal and the flux through any closed surface is zero, being the difference of what flows in and what flows out. The scalar surface integral, the flux integral and the divergence theorem form a ladder, and each rung is used in turn to convert a surface problem into a volume problem or the reverse.

## Theorem (flux through a parametrised surface)

Let $S$ be parametrised by $r(u,v)$ over a region $D$, with $r_u\times r_v$ continuous and nowhere zero, and choose the normal $n=(r_u\times r_v)/|r_u\times r_v|$. Then for a continuous field $F$,
$$\iint_S F\cdot n\,dS=\iint_D F(r(u,v))\cdot(r_u\times r_v)\,du\,dv .$$

## Proof

Partition $D$ into small rectangles of side $\Delta u,\Delta v$. The image of one rectangle is nearly the parallelogram spanned by $r_u\Delta u$ and $r_v\Delta v$, whose area is $|r_u\times r_v|\Delta u\Delta v$ and whose unit normal is $n$. The flux through it is $F\cdot n$ times that area, which is $F\cdot(r_u\times r_v)\Delta u\Delta v$. Summing and passing to the limit gives the integral, with the error controlled by the uniform continuity of $F$ and of the partial derivatives on the compact parameter region.

## Worked example

Let $F=(x,y,z)$ and $S$ the unit sphere, parametrised by $r(\phi,\theta)=(\sin\phi\cos\theta,\sin\phi\sin\theta,\cos\phi)$.

**Step 1.** Compute $r_\phi\times r_\theta=\sin\phi\,r(\phi,\theta)$, so $|r_\phi\times r_\theta|=\sin\phi$ and $n=r$.

**Step 2.** $F(r)\cdot n=r\cdot r=1$ on the sphere.

**Step 3.** Integrate: $\int_0^{2\pi}\int_0^{\pi}\sin\phi\,d\phi\,d\theta=2\pi\cdot2=4\pi$.

**Step 4.** This matches the divergence theorem with $\nabla\cdot F=3$ over the unit ball.

**Answer.** Flux $=4\pi$.

**Check.** The field is the outward unit normal, so the flux equals the surface area $4\pi$.

### Common mistake

Dropping $\sin\phi$ in the spherical cross product, which turns the sphere's area into $2\pi$ instead of $4\pi$.
