# Analytic Functions

**Analytic:** $f$ is analytic (holomorphic) on a domain $D$ if it is complex-differentiable at every point of $D$. Equivalently it satisfies Cauchy-Riemann with continuous partials, or is locally given by a convergent power series.

## Worked: z squared is entire

Check $f(z)=z^2$ with $u=x^2-y^2$ and $v=2xy$:
1. Compute the partials: $u_x=2x$, $v_y=2x$, $u_y=-2y$, $v_x=2y$.
2. Verify CR: $u_x=v_y$ and $u_y=-v_x$ at every point.
3. Differentiate directly: $f'(z)=2z$ exists everywhere.

So $z^2$ is analytic on all of $\mathbb C$; in general every polynomial is entire, with derivative from the usual power rule.

## Worked: the conjugate is analytic nowhere

Check $f(z)=\bar{z}$ with $u=x$ and $v=-y$:
1. Compute the partials: $u_x=1$ and $v_y=-1$.
2. Compare: $u_x \ne v_y$, so CR fails at every point.
3. Conclude no complex derivative exists anywhere.

So continuity is far weaker than analyticity: $\bar{z}$ is smooth as a real map but holomorphic nowhere.

## Worked: modulus squared is analytic only at zero

Check $f(z)=|z|^2$ with $u=x^2+y^2$ and $v=0$:
1. Compute the partials: $u_x=2x$, $v_y=0$, $u_y=2y$, $v_x=0$.
2. Impose CR: $2x=0$ and $2y=0$, forcing $x=y=0$.
3. Note the equations hold only at the origin, never on a neighborhood.

So CR at an isolated point does not make $f$ analytic there: analyticity needs differentiability on a whole neighborhood, and indeed a function analytic at every point is infinitely differentiable.

## Theorem (differentiability in a neighbourhood)

Let $f=u+iv$ be defined on an open set $U$. Then $f$ is analytic on $U$ if and only if $u,v$ have continuous first partials on $U$ satisfying
$$ u_x = v_y, \qquad u_y = -v_x $$
at every point of $U$.

## Proof

If $f'(z_0)$ exists then
$$ f'(z_0) = \lim_{h\to 0}\frac{f(z_0+h)-f(z_0)}{h} $$
must be the same along $h$ real and along $h$ imaginary. Along $h=t\in\mathbb{R}$ the limit is $u_x+iv_x$; along $h=it$ it is $v_y-iu_y$. Equating real and imaginary parts gives $u_x=v_y$ and $v_x=-u_y$.

Conversely, if the partials are continuous and satisfy the pair of equations, the real-linear approximation
$$ f(z_0+h)-f(z_0) = (u_x+iv_x)h + o(|h|) $$
holds with the same complex number multiplying $h$ for every direction, because the two coordinate expansions agree; dividing by $h$ and letting $h\to0$ gives the derivative. Continuity of the partials makes the $o(|h|)$ estimate uniform in direction, and analyticity on $U$ follows pointwise.

## Worked example

Take $f(z)=z^2$, so $u=x^2-y^2$ and $v=2xy$.

**Step 1.** Compute the partials: $u_x=2x$, $u_y=-2y$, $v_x=2y$, $v_y=2x$.

**Step 2.** Check the Cauchy-Riemann equations: $u_x=2x=v_y$ and $u_y=-2y=-v_x$. Both hold everywhere.

**Step 3.** The partials are polynomials, hence continuous, so $f$ is analytic on $\mathbb{C}$ with $f'(z)=u_x+iv_x=2x+2iy=2z$.

**Answer.** $f(z)=z^2$ is entire and $f'(z)=2z$.

**Check.** Differentiate directly: $\frac{d}{dz}z^2=2z$, matching. The partials at $z=1+i$ are $u_x=2$, $v_y=2$, $u_y=-2$, $v_x=2$, agreeing with $2z=2+2i$.

### Common mistake

Analytic means differentiable on an open neighbourhood, not merely at a point, and satisfying Cauchy-Riemann at one point is not enough. The function $f(z)=|z|^2=x^2+y^2$ has $u_x=2x$, $v_y=0$, so Cauchy-Riemann forces $x=0$; it is differentiable only at the origin and is nowhere analytic, even though its partials are perfectly smooth.
