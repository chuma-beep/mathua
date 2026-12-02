# Testing a field for a potential

## The cross-partial test

A field is conservative exactly when it is the gradient of a function, and on a simply connected region that happens exactly when

\[\frac{\partial Q}{\partial x} = \frac{\partial P}{\partial y}.\]

The test is one computation on the two components, and for \(\mathbf{F} = (2x + 3y,\ 4x + 5y)\) it gives 4 against 3, so the field is not conservative and no potential exists.

## Finding the potential

When the test passes, integrate either component to recover the potential. For \((2x,\ 2y)\) the cross partials are both zero, so integrating \(P\) in \(x\) gives \(x^2 + g(y)\), and differentiating that in \(y\) and comparing with \(Q\) gives \(g'(y) = 2y\). The potential is \(x^2 + y^2 + C\).

The constant matters for the integral but not for a difference of potentials, which is all a line integral asks for.

## When the test is not enough

The test is about a simply connected region. The field \((-y, x)/(x^2 + y^2)\) passes it everywhere except the origin, and its integral around a circle centred there is not zero, so no single potential exists on the punctured plane. The failure is in the domain, not in the computation.

## Theorem (curl-free on a simply connected domain implies conservative)

Let $U\subseteq\mathbb{R}^3$ be open and simply connected, and let $F$ be $C^1$ on $U$ with $\nabla\times F=0$. Then $F=\nabla f$ for some $C^2$ potential $f$ on $U$, and $\int_\gamma F\cdot dr$ depends only on the endpoints.

## Proof

Fix $p_0\in U$ and define $f(p)=\int_{\gamma_p}F\cdot dr$ along any piecewise smooth path in $U$ from $p_0$ to $p$; simple connectedness makes every closed loop null-homotopic, and Stokes' theorem gives $\oint F\cdot dr=\iint(\nabla\times F)\cdot n\,dS=0$ for each spanning surface, so $f$ is path-independent. Differentiating along the coordinate direction $e_i$ gives $\partial_i f=F_i$ because the difference quotient is the integral along a short segment, so $\nabla f=F$.

## Worked example

Let $F=(2xy,\;x^2,\;0)$ on $\mathbb{R}^3$.

**Step 1.** Check the curl: $R_y-Q_z=0$, $P_z-R_x=0$, $Q_x-P_y=2x-2x=0$.

**Step 2.** Guess the potential from $f_x=2xy$, so $f=x^2y+g(y,z)$.

**Step 3.** Then $f_y=x^2+g_y=x^2$ forces $g_y=0$; $f_z=g_z=0$.

**Step 4.** Take $f=x^2y$.

**Answer.** $F=\nabla(x^2y)$, and $\int_{(0,0,0)}^{(1,2,0)}F\cdot dr=1^2\cdot2-0=2$.

**Check.** $f(1,2,0)=2$ and $f(0,0,0)=0$; the difference is $2$.

### Common mistake

Applying the test on a domain that is not simply connected. On $\mathbb{R}^2\setminus\{0\}$ the field $F=(-y,x)/(x^2+y^2)$ has zero curl but $\oint_{|z|=1}F\cdot dr=2\pi$, so no global potential exists.
