# Integrating differential forms

A differential form is integrated by pulling it back to a parameter domain.

## Pulling back to a parameter domain

A parameterization maps a plane domain into a surface. The pullback substitutes it into the form.

The result is a multiple of the area element, so the integral becomes an ordinary double integral. Orientation is part of the data, so reversing the parameterization changes the sign.

For the unit disk the area form pulls back to \(r\,dr\wedge d\phi\), whose integral is \(\pi\), about 3.1416.

## The integral of a two-form

On a surface in three dimensions a two-form combines \(dy\wedge dz\), \(dz\wedge dx\) and \(dx\wedge dy\).

Integrating it gives the flux of the matching vector field through the surface. On the unit sphere the area form pulls back to \(\sin\theta\,d\theta\wedge d\phi\), whose integral is \(4\pi\).

## A worked flux

Take \(\omega=x\,dy\wedge dz+y\,dz\wedge dx+z\,dx\wedge dy\) over the unit sphere, which pulls back to \(\sin\theta\,d\theta\wedge d\phi\).

The \(\theta\) integral from 0 to \(\pi\) gives 2 and the \(\phi\) integral gives \(2\pi\), so the flux is \(4\pi\). That is three times the volume of the unit ball.

The factor 3 is the divergence of the position field, which the divergence theorem confirms.

## Theorem (integrating a form over a parametrised chain)

Let $c : [a,b]^k \to M$ be a smooth parametrisation of a $k$-dimensional chain and let $\omega$ be a $k$-form on $M$. Define $\int_c \omega = \int_{[a,b]^k} c^*\omega$. Then the integral depends on the parametrisation only through its orientation: if $\phi$ is an orientation-preserving reparametrisation then the value is unchanged, and an orientation-reversing one negates it.

## Proof

By definition the integral is that of the pulled-back form, which in coordinates is $g(t)\, dt^1\wedge\cdots\wedge dt^k$ and evaluates to the ordinary multiple integral $\int g$. Under a reparametrisation $c' = c\circ\phi$ we have $(c')^*\omega = \phi^*(c^*\omega)$, and the change-of-variables formula for multiple integrals contributes the Jacobian determinant $\det D\phi$. The composition $c^*\omega$ evaluated on the columns of $D\phi$ already carries that determinant, so the two effects coincide and only its sign survives.

## Worked example

Let $\omega = x\, dy$ on $\mathbb{R}^2$ and integrate along the unit circle.

**Step 1.** Parametrise $c(t) = (\cos t, \sin t)$ for $0 \le t \le 2\pi$, so $c^*x = \cos t$ and $c^*dy = \cos t\, dt$.

**Step 2.** Then $c^*\omega = \cos^2 t\, dt$ and $\int_0^{2\pi}\cos^2 t\, dt = \pi$.

**Step 3.** Now reverse: $c_-(t) = (\cos(-t), \sin(-t))$ over the same interval. Then $dy = -\cos t\, dt$ and the integral is $-\pi$.

**Answer.** $\int_c \omega = \pi$ and $\int_{c_-}\omega = -\pi$.

**Check.** The reversed curve is the same point set with opposite orientation, so the values must be opposite; the computation confirms it.

### Common mistake

Choosing an arbitrary parametrisation and expecting the same number. Orientation matters: a chain and its reverse give opposite integrals even though the underlying set is identical.
