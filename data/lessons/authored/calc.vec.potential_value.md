# Evaluating a potential

## Recovering the potential

When a field passes the cross-partial test it is the gradient of a function, and that function is found by integrating one component and matching the other. For \((2x, 2y)\), integrating \(2x\) in \(x\) gives \(x^2\) plus a function of \(y\), and comparing the \(y\)-derivative of that with \(2y\) shows the function is \(y^2\).

The result is \(x^2 + y^2\), with an arbitrary constant still to be fixed.

## Using the initial condition

A single known value removes the constant. If the potential is required to be zero at the origin, then the constant is zero and the potential at \((3, 4)\) is \(9 + 16 = 25\).

That value is also what a line integral of the field from the origin to that point returns, which is the practical use of a potential: it replaces an integral along a path with two evaluations.

## Why the constant matters

The constant changes the potential but not any difference of potentials, so it never changes a line integral between two points. Fixing it is a convention that makes the function single-valued rather than a piece of physics.

## Theorem (potential from a gradient field)

If $F=(P,Q,R)$ is $C^1$ on a simply connected domain and $\nabla\times F=0$, then there is $f$ with $\nabla f=F$, obtained by integrating $f_x=P$, then matching $f_y=Q$, then $f_z=R$; the value at a point is determined up to an additive constant.

## Proof

The existence follows from the conservative-field theorem. For the reconstruction, integrate $P$ in $x$ at fixed $y,z$ to get $f=\int P\,dx+g(y,z)$; differentiating in $y$ and comparing with $Q$ determines $g_y$, hence $g$ up to a function of $z$; the third component fixes the remaining function of $z$ up to a constant. The curl-free condition guarantees the mixed partials agree, so the three steps are consistent.

## Worked example

Let $F=(yz,\;xz,\;xy)$ and compute a potential, then its value at $(1,2,3)$.

**Step 1.** $f_x=yz$ gives $f=xyz+g(y,z)$.

**Step 2.** $f_y=xz+g_y=xz$ forces $g_y=0$, so $g=g(z)$.

**Step 3.** $f_z=xy+g'(z)=xy$ forces $g'=0$, so $g$ is constant.

**Step 4.** Take $f=xyz$; then $f(1,2,3)=6$ and $f(0,0,0)=0$.

**Answer.** $f=xyz+C$, and the potential difference from the origin is $6$.

**Check.** $\nabla(xyz)=(yz,xz,xy)=F$.

### Common mistake

Adding an arbitrary function of $(y,z)$ and then forgetting to differentiate it. Each integration constant may depend only on the variables not yet integrated.
