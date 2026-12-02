# Green's identities for the Laplacian

Green's identities are integration by parts for the Laplacian. They move a derivative from one factor to the other and produce the boundary terms that carry flux.

## The divergence theorem

The identities all follow from the divergence theorem applied to a vector field built from the two functions. The boundary integral is the flux of that field through the normal.

## The first identity

The first identity relates the integral of one function times the Laplacian of another to the integral of the gradients and a boundary flux. It is the weak form used to define a harmonic function.

## The second identity

The second identity is the antisymmetric difference of the first identity applied in both orders. The Laplacian terms stay and the boundary terms carry the normal derivatives, which is why it produces the jump conditions across a surface.

To check your understanding, build the vector field, integrate one Laplacian by parts and subtract the two orderings.

The identities are the reason a boundary-value problem can be rewritten as an integral equation, and every Green's function construction begins with them.

## Theorem (Green's second identity)

For a bounded region $\Omega$ with piecewise smooth boundary and $u,v\in C^2(\overline\Omega)$,
$$\int_\Omega (u\Delta v-v\Delta u)\,dx=\oint_{\partial\Omega}\Bigl(u\frac{\partial v}{\partial n}-v\frac{\partial u}{\partial n}\Bigr)dS .$$

## Proof

Apply the divergence theorem to the field $F=u\nabla v-v\nabla u$. Its divergence is $u\Delta v+\nabla u\cdot\nabla v-v\Delta u-\nabla v\cdot\nabla u=u\Delta v-v\Delta u$, and its normal component is $u\,\partial_nv-v\,\partial_nu$, so the divergence theorem gives the identity at once.

## Worked example

Take the unit disc with $u=r^2$ and $v=\log r$.

**Step 1.** $\Delta u=4$ and $\Delta v=0$ away from the origin, so the left side is $-4\int_\Omega\log r\,dA$.

**Step 2.** With polar coordinates, $\int_\Omega\log r\,dA=2\pi\int_0^1 r\log r\,dr=2\pi\bigl(-\frac14\bigr)=-\frac{\pi}{2}$.

**Step 3.** Hence the left side is $2\pi$. On the boundary $u=1$, $v=0$, $\partial_nv=1$ and $\partial_nu=2$, so the right side is $\oint(1\cdot1-0)\,dS=2\pi$.

**Answer.** Both sides equal $2\pi$, as the identity requires.

**Check.** The unit circle has length $2\pi$, which is exactly the boundary integral.

### Common mistake

Using the outward normal for one function and the inward for the other, or forgetting that $\Delta\log r=2\pi\delta_0$ in the distributional sense so the origin cannot be included carelessly.
