# Noether's theorem

Noether's theorem pairs every continuous symmetry of a Lagrangian with a conserved quantity. A translation gives momentum, a rotation gives angular momentum and a time shift gives energy.

## A one-parameter symmetry

A symmetry is a one-parameter family of transformations of the dependent and independent variables that leaves the action unchanged. The Lagrangian may change by a total derivative, which does not affect the equations of motion.

## The conserved current

The variation of the Lagrangian under the symmetry is integrated by parts. The Euler-Lagrange equation removes the bulk term, and the surviving boundary expression is constant along every solution.

## Examples

Invariance under a spatial translation gives conservation of momentum. Invariance under a time translation gives conservation of energy, and invariance under a rotation gives conservation of angular momentum.

To check your understanding, write the transformation, vary the Lagrangian and match a translation to momentum.

Noether's theorem is the reason conservation laws exist at all, and it converts a symmetry check into a conserved quantity without solving the equation.

## Theorem (Noether's theorem, one-parameter case)

If $L$ does not depend explicitly on $x$, then along any solution of the Euler–Lagrange equation the quantity
$$H=p\,y'-L,\qquad p=L_{y'},$$
is constant. If $L$ is invariant under $y\mapsto y+\varepsilon$, then $p$ itself is constant.

## Proof

Because $L_x=0$, $\dfrac{d}{dx}L=L_yy'+L_{y'}y''$. Substituting $L_y=\dfrac{d}{dx}L_{y'}$ from Euler–Lagrange gives $\dfrac{d}{dx}L=y'\dfrac{d}{dx}p+p\,y''=\dfrac{d}{dx}(py')$. Hence $\dfrac{d}{dx}(py'-L)=0$. For the shift symmetry, $L$ does not depend on $y$, so $L_y=0$ and Euler–Lagrange reduces to $\dfrac{d}{dx}p=0$.

## Worked example

The harmonic oscillator $L=\tfrac12\dot q^2-\tfrac12q^2$ has no explicit time dependence.

**Step 1.** $p=\dot q$, so $H=\dot q^2-L=\tfrac12\dot q^2+\tfrac12q^2$.

**Step 2.** Along $q=\cos t$ this equals $\tfrac12\sin^2t+\tfrac12\cos^2t=\tfrac12$.

**Step 3.** $L$ is not invariant under $q\mapsto q+\varepsilon$ (the potential changes), so $p$ is not conserved: $p=-\sin t$.

**Answer.** Energy is conserved; momentum is not.

**Check.** $\dfrac{dH}{dt}=\dot q\ddot q+q\dot q=\dot q(-q)+q\dot q=0$.

### Common mistake

Applying Noether to any symmetry of the equation rather than of the Lagrangian. The potential term breaks the shift symmetry even though the differential equation is linear.
