# Cauchy-Riemann Equations

**Cauchy-Riemann equations:** Write $f(z)=u(x,y)+iv(x,y)$ with $z=x+iy$. If $f$ is complex-differentiable at a point then $u_x=v_y$ and $u_y=-v_x$ there; with continuous partials these equations are also sufficient.

## Worked: z squared satisfies CR everywhere

Test $f(z)=z^2$ with $u=x^2-y^2$ and $v=2xy$:
1. Differentiate in $x$: $u_x=2x$ and $v_x=2y$.
2. Differentiate in $y$: $u_y=-2y$ and $v_y=2x$.
3. Compare: $u_x=2x=v_y$ and $u_y=-2y=-v_x$ at every point.

So $z^2$ satisfies CR everywhere and is entire; polynomials pass the test because their real and imaginary parts are matched in degree.

## Worked: the conjugate fails CR everywhere

Test $f(z)=\bar{z}$ with $u=x$ and $v=-y$:
1. Differentiate in $x$: $u_x=1$ and $v_x=0$.
2. Differentiate in $y$: $u_y=0$ and $v_y=-1$.
3. Compare: $u_x=1 \ne -1=v_y$, so the first equation already fails.

So $\bar{z}$ is analytic nowhere: reflection across the real axis reverses orientation, which no complex derivative can do.

## Worked: e to the z satisfies CR everywhere

Test $f(z)=e^z$ with $u=e^x\cos y$ and $v=e^x\sin y$:
1. Differentiate in $x$: $u_x=e^x\cos y$ and $v_x=e^x\sin y$.
2. Differentiate in $y$: $u_y=-e^x\sin y$ and $v_y=e^x\cos y$.
3. Compare: $u_x=v_y$ and $u_y=-v_x$ at every point.

So $e^z$ is entire: the exponential differentiates itself in $x$ while the $y$-derivative rotates through sine and cosine to match.

## Theorem (Cauchy-Riemann equations)

If $f=u+iv$ is complex differentiable at $z_0=x_0+iy_0$, then the first partials of $u$ and $v$ exist there and satisfy $u_x=v_y$, $u_y=-v_x$. If those partials are continuous on a neighbourhood and satisfy the equations, then $f$ is differentiable there with
$$ f'(z_0)=u_x(z_0)+iv_x(z_0). $$

## Proof

Write $h=s+it$. Complex differentiability says $f(z_0+h)-f(z_0)=ch+o(|h|)$ for $c=f'(z_0)$. Expanding $ch=(a+ib)(s+it)=(as-bt)+i(bs+at)$ and comparing with the real-linear expansion of $(u,v)$ gives
$$ u_x=a,\quad u_y=-b,\quad v_x=b,\quad v_y=a, $$
which is exactly $u_x=v_y$ and $u_y=-v_x$, with $c=u_x+iv_x$. The converse is the same expansion run backwards, with continuity of the partials controlling the remainder.

## Worked example

Let $f(z)=e^{x}(\cos y+i\sin y)$, so $u=e^x\cos y$ and $v=e^x\sin y$.

**Step 1.** Partials: $u_x=e^x\cos y$, $u_y=-e^x\sin y$, $v_x=e^x\sin y$, $v_y=e^x\cos y$.

**Step 2.** Verify: $u_x=v_y=e^x\cos y$ and $u_y=-v_x=-e^x\sin y$. Both hold for all $(x,y)$.

**Step 3.** The partials are continuous everywhere, so $f$ is entire with
$$ f'(z)=u_x+iv_x=e^x\cos y+ie^x\sin y=f(z). $$

**Answer.** $f(z)=e^z$ is entire and equals its own derivative.

**Check.** At $z=0$: $f(0)=1$ and $f'(0)=1$. At $z=i\pi/2$: $f=i$ and $f'=i$, consistent with $f'=f$.

### Common mistake

The equations alone, without continuity of the partials, do not imply differentiability. The standard example is $f(z)=z^5/|z|^4$ for $z\ne0$ and $f(0)=0$, written in polar form as $f=(\cos5\theta+i\sin5\theta)r$; along every line through the origin it is linear, so all directional derivatives exist and Cauchy-Riemann holds at $0$, yet $f$ is not differentiable at $0$ because $|f(z)|=|z|$ is not $o(|z|)$.
