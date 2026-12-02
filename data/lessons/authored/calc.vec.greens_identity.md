# Green's identities

Green's identities are integration-by-parts formulas for the Laplacian. They relate a boundary integral of u times the normal derivative of v to interior gradients and the Laplacian.

## The first identity

The first Green identity integrates u times the normal derivative of v over the boundary. The interior integral contains the dot product of the gradients plus u times the Laplacian of v. It is the divergence theorem applied to u grad v.

## Boundary term

For linear functions on the unit square, the gradients are constant. The boundary term becomes the area times their dot product. This makes the identity easy to check numerically.

## Symmetry

Swapping u and v leaves the gradient dot product unchanged. The boundary terms are symmetric when the functions are harmonic. The identity is the starting point for Green's functions.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Green's identities)

Let $\Omega$ be a bounded domain with piecewise smooth boundary and outward normal $\nu$, and let $u, v$ be $C^2$ on a neighbourhood of $\bar\Omega$. Then

$$\int_\Omega (\nabla u\cdot\nabla v + u\,\Delta v)\,dV = \int_{\partial\Omega} u\,\partial_\nu v\,dS,$$

and subtracting the same identity with $u$ and $v$ interchanged,

$$\int_\Omega (u\,\Delta v - v\,\Delta u)\,dV = \int_{\partial\Omega}\left(u\,\partial_\nu v - v\,\partial_\nu u\right)dS.$$

## Proof

Apply the divergence theorem to the field $u\nabla v$. Its divergence is $\nabla u\cdot\nabla v + u\Delta v$ by the product rule, and its normal component is $u\,\partial_\nu v$. The second identity follows by antisymmetrising.

## Worked example

Take $\Omega = [0,1]^2$, $u = x$, $v = x^2$, and verify the first identity numerically.

**Step 1.** Gradients: $\nabla u = (1,0)$ and $\nabla v = (2x,0)$, so $\nabla u\cdot\nabla v = 2x$ and $\int_\Omega 2x\,dA = 1$.

**Step 2.** Laplacian of $v$: $\Delta v = 2$, so $\int_\Omega u\Delta v = \int_0^1\int_0^1 2x\,dx\,dy = 1$.

**Step 3.** Boundary integral. On $x = 1$ the outward normal is $(1,0)$, so $\partial_\nu v = 2$ and $u = 1$, contributing $2$ times the side length $1$. On $x = 0$, $u = 0$. On the two horizontal sides $\partial_\nu v = 0$ because $\nabla v$ has no $y$ component. The integral is $2$.

**Answer.** Left side $1 + 1 = 2$, right side $2$.

**Check.** Both sides match, and the identity holds despite $u$ not being harmonic on one side of the pair, since only $v$ needs a Laplacian there.

### Common mistake

The normal is outward at every piece of the boundary. Using an inward normal on one side flips that side's sign and destroys the equality, which is the usual source of a missing minus sign.
