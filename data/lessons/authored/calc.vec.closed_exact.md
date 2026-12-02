# Closed and exact forms

A form is closed when its exterior derivative is zero. It is exact when it is the exterior derivative of another form. Exact forms are always closed, but the converse depends on the domain.

## The closed test

For a one-form in the plane, closed means the mixed partials of its coefficients agree. For a y dx plus b x dy, the coefficient of dx wedge dy is b minus a. The form is closed exactly when that coefficient is zero.

## Finding a potential

An exact one-form is the differential of a scalar function. For constant coefficients, the potential is a x plus b y. Evaluating the potential at a point gives the value the form integrates to along a path from the origin.

## The punctured plane

The angle form is closed on the plane with the origin removed. It is not exact there because its integral around a loop around the origin is nonzero. The hole in the domain is the obstruction.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (closed versus exact, and the Poincaré lemma)

A form $\omega$ is closed if $d\omega = 0$ and exact if $\omega = d\eta$ for some form $\eta$. Every exact form is closed, because $d^2 = 0$. Conversely, on a star-shaped open set (in particular on $\mathbb{R}^n$ or any convex set) every closed form is exact.

## Proof

Exactness implies closedness immediately from $d^2 = 0$. For the converse on a star-shaped $U$ with respect to the origin, define the homotopy operator $K$ on $k$-forms by

$$(K\omega)_p(v_1,\ldots,v_{k-1}) = \int_0^1 t^{k-1}\, \omega_{tp}(p, v_1, \ldots, v_{k-1})\, dt.$$

A direct computation using the fundamental theorem of calculus gives $\omega = d(K\omega) + K(d\omega)$. If $d\omega = 0$ then $\omega = d(K\omega)$ is exact. Star-shapedness is what makes the ray $t p$, $0 \le t \le 1$, stay inside $U$, so the integral is defined.

## Worked example

On $\mathbb{R}^2 \setminus \{0\}$ take $\omega = \dfrac{x\, dy - y\, dx}{x^2 + y^2}$.

**Step 1.** Check closedness: in polar coordinates $x = r\cos\theta$, $y = r\sin\theta$, this form is exactly $d\theta$, so $d\omega = d^2\theta = 0$ on the punctured plane.

**Step 2.** Integrate over the unit circle $\gamma(t) = (\cos t, \sin t)$. Then $x\,dy - y\,dx = \cos^2 t\, dt + \sin^2 t\, dt = dt$, and $x^2+y^2 = 1$.

**Step 3.** Hence $\oint_\gamma \omega = \int_0^{2\pi} dt = 2\pi \neq 0$.

**Answer.** $\omega$ is closed but not exact on $\mathbb{R}^2\setminus\{0\}$.

**Check.** An exact form integrates to zero over a closed loop by Stokes, since the loop bounds no surface inside the punctured plane. The nonzero $2\pi$ confirms no global primitive $\theta$ exists.

### Common mistake

Concluding "closed hence exact" without checking the domain. The punctured plane is not simply connected, and that failure is exactly what the $2\pi$ detects.
