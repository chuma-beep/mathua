# The second variation

The second variation decides whether a stationary curve is a minimum, a maximum or a saddle. Its sign is governed by a Sturm-Liouville problem, and a conjugate point marks where the extremal stops being minimal.

## The quadratic form

Differentiating the functional twice gives a quadratic form in the perturbation. The coefficient of the squared slope is the second derivative of the Lagrangian with respect to the slope.

## Legendre condition

A minimum requires that coefficient to be positive at every point. A negative value means a perturbation that lowers the functional, so the stationary curve cannot be a minimum.

## Conjugate points

The sign of the second variation is decided by a Jacobi equation. If a non-trivial solution vanishes at an interior point before the endpoint, that point is conjugate and the extremal is not a local minimum.

To check your understanding, differentiate the functional twice, evaluate the slope coefficient and write the Jacobi equation.

Stationarity is necessary but not sufficient, and the second variation is the test that separates a minimum from a saddle.

## Theorem (second variation and the Jacobi condition)

For $J=\int_a^bL\,dx$ with $L_{yy},L_{yy'},L_{y'y'}$ continuous and the Legendre condition $L_{y'y'}>0$, a stationary curve is a strict local minimum if and only if it has no conjugate point in $(a,b]$; the second variation is
$$\delta^2J=\int_a^b\Bigl(L_{yy}h^2+2L_{yy'}hh'+L_{y'y'}h'^2\Bigr)dx.$$

## Proof

Expand $J[y+\varepsilon h]$ to second order; the linear term vanishes at a stationary curve, leaving the displayed quadratic form. Completing the square or integrating by parts casts it as $\int L_{y'y'}\bigl(h'+\tfrac{L_{yy'}}{L_{y'y'}}h\bigr)^2dx+\int Wh^2dx$ with $W=L_{yy}-\tfrac{d}{dx}\tfrac{L_{yy'}}{L_{y'y'}}$; positivity for all $h$ fails exactly when the Jacobi equation $-(P h')'+Wh=0$ has a nontrivial solution vanishing at $a$ and at some point before $b$, that is a conjugate point.

## Worked example

Length on the unit sphere between two points separated by $\theta_0$.

**Step 1.** The energy functional is $\tfrac12\int\dot\theta^2dt$ with $L=\tfrac12\dot\theta^2$ and $L_{\dot\theta\dot\theta}=1>0$.

**Step 2.** The second variation about a meridian is $\int h'^2dt\ge0$.

**Step 3.** The Jacobi equation is $h''=0$, whose solutions vanish at $t=0$ and next at $t=\pi$; so for $\theta_0<\pi$ there is no conjugate point and the meridian is a strict minimum.

**Answer.** Meridians of length below $\pi$ minimise; at length $\pi$ the north and south poles are conjugate and the minimiser ceases to be unique.

**Check.** On a sphere the geodesic through antipodal points is not unique, which matches the disappearance of the strict minimum at the conjugate point.

### Common mistake

Concluding minimality from the Legendre condition alone. Positive $L_{y'y'}$ without the Jacobi test only shows the second variation is positive for short intervals.
