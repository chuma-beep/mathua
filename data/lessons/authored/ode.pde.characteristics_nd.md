# Characteristics in higher dimensions

A first-order linear partial differential equation transports its initial data along curves. In more than one space dimension the curves are characteristics, and their geometry decides whether a solution exists near a surface.

## Characteristic surfaces

A surface is non-characteristic when the coefficient vector of the equation is not tangent to it. Data posed on a non-characteristic surface determine the normal derivative and hence a Taylor series for the solution.

## Transport in several variables

For a constant coefficient equation with no source term, the solution is constant along every line whose direction is the coefficient vector. The initial data therefore propagates unchanged along those lines.

## Breakdown

Two characteristics that meet carry the data from different initial points. If the data disagree the solution cannot be single-valued at the meeting point, and a classical solution stops existing there.

To check your understanding, write the coefficient vector, write the characteristic lines and find where two characteristics meet.

The characteristic geometry is the same in any dimension; what changes is that surfaces, not just curves, can be characteristic.

## Theorem (higher-dimensional transport)

For a constant vector $a\in\mathbb R^n$, every $C^1$ solution of $u_t+a\cdot\nabla_xu=0$ is constant along the lines $x=x_0+at$, so $u(t,x)=u_0(x-at)$. The map $(t,x)\mapsto x-at$ is invertible, so the initial datum determines the solution uniquely.

## Proof

Set $\phi(s)=u(t+s,x+as)$. Then $\phi'(s)=u_t+a\cdot\nabla u=0$, so $\phi$ is constant; evaluating at $s=-t$ gives $u(t,x)=u(0,x-at)$. Conversely differentiating $u_0(x-at)$ gives $u_t=-a\cdot\nabla u_0$ and $a\cdot\nabla u=a\cdot\nabla u_0$, which sum to zero.

## Worked example

Solve $u_t+u_x+u_y=0$ with $u(0,x,y)=xy$.

**Step 1.** Here $a=(1,1)$, so characteristics move as $x=x_0+t$, $y=y_0+t$.

**Step 2.** Thus $u(t,x,y)=u_0(x-t,y-t)$.

**Step 3.** With $u_0(x,y)=xy$ we get $u=(x-t)(y-t)$.

**Answer.** $u(t,x,y)=xy-t(x+y)+t^2$.

**Check.** $u_t=-(x+y)+2t$, $u_x=y-t$, $u_y=x-t$; the sum is zero, and $u(0,x,y)=xy$.

### Common mistake

Shifting only one coordinate, or reversing the sign of the shift. The whole profile is transported by the full vector $at$.
