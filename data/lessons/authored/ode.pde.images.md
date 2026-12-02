# The method of images

The method of images enforces a boundary condition by adding a mirror source outside the domain.

## Place the image source

Reflect the real source across the boundary. The image has the sign that makes the boundary value cancel or match. Its position is the mirror point of the real source.

## Enforce the boundary condition

The potential is the sum of the real and image contributions. On the boundary the two contributions combine to the prescribed value. This is why the image is placed outside the physical domain.

## Evaluate the potential

At a point inside the domain, add the distances to the real and image sources. The resulting expression satisfies Laplace's equation and the boundary condition. The method works best for simple geometries such as a line or a plane.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (method of images)

For the heat equation on the half-line $x>0$ with Dirichlet condition $u(0,t)=0$ and data $u_0$, the solution equals the whole-line solution with the odd extension $u_0^{\text{odd}}(x)=u_0(x)$ for $x>0$ and $-u_0(-x)$ for $x<0$. The reflected source cancels the boundary value at every time.

## Proof

The odd extension is integrable and antisymmetric, so the convolution with the symmetric kernel $G$ preserves antisymmetry: $u(t,0)=\int G(-y,t)u_0^{\text{odd}}(y)\,dy=0$ because $G$ is even and the integrand is odd. For $x>0$ the negative half-line contribution equals the effect of a mirror source at $-x$ with opposite sign, which is the stated image construction, and the whole-line solution is already known to solve the equation.

## Worked example

Half-line heat flow with $u(0,t)=0$ and $u(x,0)=1$ for $0<x<1$, zero beyond.

**Step 1.** The odd extension is $+1$ on $(0,1)$ and $-1$ on $(-1,0)$.

**Step 2.** Hence $u(t,x)=\int_0^1\bigl[G(x-y,t)-G(x+y,t)\bigr]dy$.

**Step 3.** As $x\to0^+$ the two kernels coincide and the bracket vanishes, giving the boundary condition.

**Answer.** $u(t,x)=\Phi\bigl(\tfrac{1-x}{\sqrt{4t}}\bigr)-\Phi\bigl(\tfrac{x-1}{\sqrt{4t}}\bigr)-\Phi\bigl(\tfrac{-x}{\sqrt{4t}}\bigr)+\Phi\bigl(\tfrac{-x-1}{\sqrt{4t}}\bigr)$ with $\Phi$ the standard normal distribution function.

**Check.** At $x=0$ the four terms cancel in pairs, matching the Dirichlet condition.

### Common mistake

Using an even extension, which enforces the Neumann condition $u_x(0,t)=0$ instead of the Dirichlet one.
