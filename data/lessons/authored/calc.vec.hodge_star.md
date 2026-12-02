# The Hodge star operator

The Hodge star pairs a \(k\)-form with an \((n-k)\)-form using the metric and the volume form.

## The definition on a basis

On an oriented space with a metric the star of a basis form is the complementary basis form, with a sign.

The defining identity is that a form wedged with the star of another gives their inner product times the volume form. Applying the star twice to a one-form multiplies by -1 in two dimensions and by 1 in three dimensions.

## The star in three dimensions

The other basis one-forms follow by cyclic symmetry. The star of the constant function is the volume form.

The star converts a vector field into a two-form. A field with components 2, 3 and -1 becomes \(2\,dy\wedge dz+3\,dz\wedge dx-dx\wedge dy\).

Its integral over the unit cube is 4, since each basis two-form integrates to 1 there.

## The codifferential

The codifferential repeats the star around the derivative, with a sign.

On one-forms it gives minus the divergence, so a divergence-free field is co-closed. For \(x\,dx+y\,dy+z\,dz\) the star has derivative \(3\,dx\wedge dy\wedge dz\), so the codifferential is -3.

The Laplacian is then two first-order operators. That splitting is why the star earns its place.

## Theorem (the Hodge star and the codifferential)

On an oriented Riemannian $n$-manifold the Hodge star $\star : \Omega^k \to \Omega^{n-k}$ is defined by $\alpha \wedge \star\beta = \langle \alpha, \beta\rangle\, dV$. On $\mathbb{R}^3$ with the Euclidean metric, $\star(dx) = dy\wedge dz$, $\star(dy) = dz\wedge dx$, $\star(dz) = dx\wedge dy$, and cyclically $\star(dx\wedge dy) = dz$, $\star(dy\wedge dz) = dx$, $\star(dz\wedge dx) = dy$. The codifferential is $\delta = (-1)^{nk+n+1}\star d\star$ on $k$-forms in dimension $n$, it satisfies $\delta^2 = 0$, and the Hodge Laplacian is $\Delta = d\delta + \delta d$.

## Proof

The defining relation determines $\star$ uniquely, since $\alpha \wedge \star\beta$ is a top form proportional to $dV$ and the pairing is nondegenerate. For the listed values, check that $dx \wedge (dy\wedge dz) = dx\wedge dy\wedge dz$ and $\langle dx, dx\rangle = 1$; the diagonal form of the metric gives the rest by linearity. Because $d^2 = 0$ and $\star\star = \pm 1$ acts as a scalar on $k$-forms, $\delta^2 = 0$ follows directly. On functions $\Delta = \delta d$ since $d$ of a function has degree one and $\delta$ of a function is zero, and the computation below shows $\Delta f = -(f_{xx}+f_{yy}+f_{zz})$, so $\Delta$ is the negative Euclidean Laplacian.

## Worked example

Let $f$ be smooth on $\mathbb{R}^3$ and compute $\Delta f = d\delta f + \delta d f$.

**Step 1.** On a $0$-form, $\delta f$ vanishes: $\star f = f\,dx\wedge dy\wedge dz$, whose exterior derivative is zero, so $d(\star f) = 0$.

**Step 2.** Then $df = f_x\,dx + f_y\,dy + f_z\,dz$ and $\star df = f_x\,dy\wedge dz + f_y\,dz\wedge dx + f_z\,dx\wedge dy$.

**Step 3.** Apply $d$ and use $d(g\,dy\wedge dz) = g_x\,dx\wedge dy\wedge dz$, cyclically: $d\star df = (f_{xx} + f_{yy} + f_{zz})\,dx\wedge dy\wedge dz$.

**Step 4.** Apply $\star$ to the volume form, which returns the function $f_{xx}+f_{yy}+f_{zz}$, and multiply by the sign $(-1)^{nk+n+1} = (-1)^{7} = -1$ for $n = 3$, $k = 1$.

**Answer.** $\Delta f = -(f_{xx} + f_{yy} + f_{zz})$, the negative Euclidean Laplacian.

**Check.** With $f = x^2+y^2+z^2$ the answer gives $-6$; computing the second derivatives directly gives $2+2+2 = 6$, so the sign is consistent.

### Common mistake

Dropping the sign in the codifferential. With $\delta = +(-1)^{nk+n+1}\star d\star$ the Laplacian is $d\delta + \delta d$, a nonnegative operator on closed forms up to sign conventions; using the wrong sign makes the Laplacian positive definite when it should be negative definite, and every maximum principle statement flips with it.
