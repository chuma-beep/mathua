# Cauchy-Goursat Theorem

**Cauchy-Goursat:** If $f$ is analytic inside and on a simple closed contour $C$, then $\oint_C f(z)\,dz=0$. Goursat's proof needs only analyticity, not continuity of $f'$; locally $f$ then has a path-independent antiderivative.

## Worked: integral of z squared over a triangle is zero

Integrate $f(z)=z^2$ around any triangle $T$:
1. Take the antiderivative $F(z)=z^3/3$, valid everywhere since $z^2$ is entire.
2. Walk the three edges: consecutive endpoint values telescope and cancel.
3. Total 0: the starting and ending values of $F$ coincide.

So entire functions integrate to zero over closed loops; analyticity on and inside the loop supplies the antiderivative locally.

## Worked: one over z breaks the conclusion

Integrate $f(z)=1/z$ around $|z|=1$:
1. Check the hypothesis: $f$ is not analytic at 0, which lies inside the circle.
2. Compute directly: the integral is $2\pi i \ne 0$.
3. Diagnose: the interior singularity voids the theorem.

So the hypothesis "analytic everywhere inside" is sharp: one interior pole changes the integral from 0 to $2\pi i$.

## Worked: Goursat bisection on a triangle

Sketch why only analyticity is needed, for a triangle $T$:
1. Split $T$ into 4 congruent subtriangles; one of them, call it $T_1$, carries at least a quarter of the integral.
2. Repeat: nested triangles $T \supset T_1 \supset T_2 \supset \cdots$ shrink to a point $z_0$ while concentrating the integral.
3. Linearize at $z_0$: analyticity makes $f$ nearly linear there, and linear functions integrate to 0 over triangles, squeezing the integral to 0.

So Goursat's subdivision removes the continuity-of-$f'$ assumption: analyticity plus shrinking geometry already forces the integral to vanish, which then yields local antiderivatives and infinite differentiability.

## Theorem (Cauchy–Goursat)

Let $f$ be analytic on a simply connected domain $\Omega$ and let $\gamma$ be a closed piecewise smooth curve in $\Omega$. Then
$$\oint_\gamma f(z)\,dz = 0 .$$

## Proof

Write $f = u + iv$ and $dz = dx + i\,dy$, so
$$f\,dz = (u\,dx - v\,dy) + i\,(v\,dx + u\,dy).$$
On a curve bounding a region $D \subset \Omega$, Green's theorem gives
$$\oint_\gamma f\,dz = -\iint_D (v_x + u_y)\,dA + i\iint_D (u_x - v_y)\,dA .$$
The Cauchy–Riemann equations $u_x = v_y$ and $u_y = -v_x$ make both integrands vanish. Goursat's contribution removes the hypothesis that $f'$ is continuous: subdivide the interior into $4^n$ triangles, note that the integral over the union is the sum, and show the total is $O(4^{-n})$ by the differentiability estimate $f(z) - f(a) - f'(a)(z-a) = o(|z-a|)$. Letting $n \to \infty$ gives $0$.

## Worked example

Compute $\displaystyle\oint_{|z|=1} \frac{e^{z^2}}{z-3}\,dz$.

**Step 1.** The integrand is $e^{z^2}/(z-3)$. The numerator is entire and the denominator vanishes only at $z = 3$.

**Step 2.** The disc $|z| \le 1$ lies at distance $2$ from $z=3$, so the integrand is analytic on a neighbourhood of the closed disc.

**Step 3.** By Cauchy–Goursat the integral over the closed curve is $0$.

**Answer.** $0$.

**Check.** The ML bound gives only $|\oint| \le 2\pi \cdot \max_{|z|=1}|e^{z^2}|/2 \le \pi e$, which is consistent with but does not prove $0$; the theorem, not the estimate, is what closes the argument.

### Common mistake

Applying the theorem to $1/z$ on $|z| = 1$. The function is analytic on the punctured plane but not at $0$, which lies inside the curve, so the hypothesis fails and indeed $\oint dz/z = 2\pi i \ne 0$.
