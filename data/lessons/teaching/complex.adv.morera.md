# Morera's Theorem

## The converse of Cauchy

Morera's theorem is the converse of Cauchy's theorem. If a function is continuous on a domain and its integral over every triangle inside the domain is zero, then the function is analytic. Cauchy's theorem says analytic functions have this property; Morera says the property characterizes them.

The triangle hypothesis is convenient because triangles are convex and the proof can use a primitive. Define a primitive by integrating from a fixed base point along a path. The triangle condition makes the integral path-independent, and the resulting primitive has derivative equal to the original function.

Once a primitive exists, the original function is the derivative of an analytic function, hence analytic. This argument also shows that Morera's theorem implies the existence of primitives on simply connected domains. The triangle condition is a local substitute for simple connectivity.

## Triangles and analyticity

The theorem only needs the triangle condition, not the integral over every closed curve. On a convex domain, every closed polygonal curve can be decomposed into triangles, so the triangle condition extends to all closed curves. This is why triangles are the right building blocks.

Continuity is essential. A function that is not continuous can have zero triangle integrals and still fail to be analytic. The proof uses continuity to compare the primitive with a difference quotient, and without it the limiting argument breaks down.

Morera is often used to prove that a limit of analytic functions is analytic. If a sequence converges uniformly on compact sets, the limit is continuous, and its triangle integrals are limits of the integrals of the approximants. Each approximant has zero triangle integral by Cauchy's theorem, so the limit does too.

## Using Morera

To apply Morera, verify continuity first, then show that the integral over every triangle vanishes. In practice, one shows that the function is a uniform limit of analytic functions, or that it has a primitive. Both routes are common in convergence theorems and in constructions of analytic functions by series.

Morera also proves that a continuous function with continuous partial derivatives satisfying the Cauchy-Riemann equations is analytic. The triangle integral can be converted into a boundary integral, and the Cauchy-Riemann equations make the integrand exact, so the integral vanishes.

A typical exam question gives a piecewise definition and asks whether the function is analytic at a junction. Morera can establish analyticity on each piece, but continuity and the matching of derivatives at the junction require separate checks. The theorem does not replace those checks.

## Theorem (Morera)

Let $f$ be continuous on a domain $D$ and suppose $\oint_{\partial T} f(z)\,dz = 0$ for every closed triangle $T \subset D$. Then $f$ is analytic on $D$.

## Proof

Fix $a \in D$ and define $F(z) = \int_a^z f(\zeta)\,d\zeta$ along polygonal paths. The triangle hypothesis makes this independent of the path: two paths together bound a polygon that can be cut into triangles, and each triangle integral vanishes.

For $z$ and $z+h$ close, the path to $z+h$ can be taken as the path to $z$ plus the segment, so
$$F(z+h) - F(z) = \int_z^{z+h} f(\zeta)\,d\zeta .$$
Subtracting $h f(z)$ and estimating,
$$\left|\frac{F(z+h)-F(z)}{h} - f(z)\right| \le \frac{1}{|h|}\int_0^1 |f(z+th) - f(z)|\,|h|\,dt \le \sup_{|w-z|\le|h|}|f(w)-f(z)|,$$
which tends to $0$ with $h$ by continuity. So $F' = f$. A function with a primitive is analytic, and the derivative of an analytic function is analytic, so $f = F'$ is analytic.

## Worked example

**Step 1.** Take $f(z) = \bar z$ on the unit disc. It is continuous, so the hypothesis is testable.

**Step 2.** Parametrise the unit circle by $z = e^{i\theta}$, so $\bar z = e^{-i\theta}$ and $dz = i e^{i\theta}d\theta$.

**Step 3.** Compute
$$\oint_{|z|=1}\bar z\,dz = \int_0^{2\pi} e^{-i\theta}\, i e^{i\theta}\,d\theta = i\int_0^{2\pi} d\theta = 2\pi i .$$

**Step 4.** The integral is not zero, so Morera's hypothesis fails. And indeed $\bar z$ is nowhere analytic: the Cauchy–Riemann equations give $u_x = 1$ and $v_y = -1$, which cannot both hold.

**Answer.** $\bar z$ is the standard example of a continuous function that Morera correctly refuses to certify; the hypothesis is genuinely needed.

**Check.** On a triangle with vertices $0$, $1$, $i$, direct integration of $\bar z$ also gives a nonzero value, so the failure is not a quirk of the circle.

### Common mistake

Reading Morera as "continuous plus zero integral around circles implies analytic". The hypothesis is about triangles, and it must hold for every triangle in the domain. A single family of curves is not enough.
