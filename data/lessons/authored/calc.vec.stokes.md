# Stokes' theorem

## Circulation and flux of curl

Stokes' theorem equates the circulation of a field around a closed curve with the flux of its curl through any surface the curve bounds:

\[\oint_C \mathbf{F} \cdot d\mathbf{r} = \iint_S (\nabla \times \mathbf{F}) \cdot d\mathbf{S}.\]

It generalises Green's theorem from the plane to a surface in space, and the plane version is the case where the surface is flat and lies in the \(xy\)-plane.

## A flat surface

For \((ay, bx, 0)\) the curl is \((0, 0, b - a)\), a constant pointing up. Over a rectangle of sides \(p\) and \(q\) in a horizontal plane the flux is \((b-a)pq\), and that is also the circulation around the boundary.

Because the answer does not depend on which surface spans the curve, a wobbly surface can be replaced by a flat one, which is the usual reason to reach for the theorem.

## Why the surface does not matter

Two surfaces with the same boundary enclose a volume, and the flux of a curl through the boundary of any closed volume is zero -- the divergence theorem applied to a curl, and the divergence of a curl is identically zero. The two fluxes therefore agree, which is why the statement can leave the surface unspecified.

## Theorem (Stokes)

Let $S$ be an oriented piecewise smooth surface with boundary $\partial S$ given the induced orientation, and let $F$ be $C^1$ near $S$. Then
$$\oint_{\partial S}F\cdot dr=\iint_S(\nabla\times F)\cdot n\,dS.$$

## Proof

It suffices to prove the identity for a small parallelogram, because a general surface is a union of such pieces and the interior edge integrals cancel. On the parallelogram spanned by $h u$ and $h v$ at $p$, the circulation is, to second order, $h^2\big(F_p\cdot(u+v-u-v)\big)$ plus the first-order variation along each edge; expanding $F$ to first order, the constant terms cancel and the surviving term is $h^2\big((DF\,u)\cdot v-(DF\,v)\cdot u\big)=h^2(\nabla\times F)(p)\cdot(u\times v)$. Dividing by the area $h^2|u\times v|$ and summing gives the result.

## Worked example

Let $S$ be the unit disc in the plane $z=0$, oriented upward, and $F=(-y,x,0)$.

**Step 1.** $\nabla\times F=(0,0,2)$.

**Step 2.** $n=(0,0,1)$, so $(\nabla\times F)\cdot n=2$.

**Step 3.** The surface integral is $2\cdot\pi=2\pi$.

**Step 4.** The boundary is the unit circle with $F\cdot dr=(-\sin t)(-\sin t)+(\cos t)(\cos t)=1$, so the line integral is $2\pi$.

**Answer.** Both sides equal $2\pi$.

**Check.** The same field and loop gave $2\pi$ in the Green's theorem lesson, which is the planar case of Stokes.

### Common mistake

Mismatching orientations. If the normal is reversed the surface integral changes sign while the boundary orientation, and hence the line integral, does not.
