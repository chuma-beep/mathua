# The Maximum Modulus Principle

## The maximum principle

The maximum modulus principle says that a nonconstant analytic function on a domain cannot attain a maximum modulus at an interior point. If the modulus has a local maximum inside the domain, the function must be constant on that domain. The maximum can occur on the boundary, and for a bounded domain it often does.

The principle follows from the open mapping property or from Cauchy's integral formula. If the modulus were maximal at an interior point, averaging over a small circle would force every value on the circle to have the same modulus, and then the function would be constant nearby. Connectedness extends the conclusion to the whole domain.

For a continuous function on a closed bounded domain that is analytic inside, the maximum modulus is attained somewhere on the boundary. This turns a two-dimensional optimization problem into a one-dimensional one. The minimum modulus does not behave the same way, because zeros can occur inside.

## The minimum principle

If an analytic function is nonzero on a domain, then its reciprocal is analytic, so the maximum principle applied to the reciprocal gives a minimum principle for the original function. A nonzero analytic function cannot attain a positive minimum modulus at an interior point unless it is constant.

Zeros are the exception. The modulus is zero at a zero, which is certainly a minimum, but the function is not constant. The correct statement therefore excludes zeros or treats them separately. On a closed bounded domain, the minimum modulus is either zero at an interior zero or attained on the boundary.

These two principles are useful for bounding solutions of equations. If a function is known on the boundary of a disc, the maximum principle bounds it inside. If it has no zeros, the minimum principle gives a lower bound as well. Together they sandwich the modulus between boundary data.

## Applications

The maximum modulus principle proves that a nonconstant polynomial must have a root. If a polynomial had no root, its reciprocal would be entire and bounded, since the polynomial tends to infinity at infinity. Liouville's theorem would then force the reciprocal to be constant, which is impossible for a nonconstant polynomial.

The principle also gives uniqueness for boundary value problems. If two analytic functions have the same boundary values on a domain, their difference is analytic and has zero boundary values, so its maximum modulus is zero and the functions agree. This is a prototype for elliptic uniqueness theorems in analysis.

Numerically, the principle warns against searching for a maximum modulus in the interior. Evaluate on the boundary, or use the structure of the function to identify candidate boundary points. For a disc, parametrize the boundary circle and reduce the problem to a trigonometric optimization, which is often simpler than a two-variable search.

## Theorem (Maximum modulus)

Let $f$ be analytic on a domain containing the closed disc $\overline{D(a,r)}$. Then
$$\max_{|z-a|\le r}|f(z)| = \max_{|z-a| = r}|f(z)|.$$
If equality holds at an interior point, $f$ is constant on the domain.

## Proof

Suppose $|f|$ attains a maximum $M$ at an interior point $z_0$. For small $\rho$ the mean value property gives
$$f(z_0) = \frac{1}{2\pi}\int_0^{2\pi} f(z_0+\rho e^{i\theta})\,d\theta .$$
If every value on that circle had modulus $< M$, the integral's modulus would be strictly less than $M$, contradicting $|f(z_0)| = M$. So on every small circle around $z_0$ there is a point where $|f| = M$. Those points accumulate at $z_0$, so by continuity $|f| \equiv M$ on a neighbourhood, and an open set where $|f|$ is constant forces $f$ constant by the open mapping theorem. Hence no interior maximum unless $f$ is constant, and the maximum over the closed disc is attained on the boundary, which is compact.

## Worked example

**Step 1.** Take $f(z) = z^2 - 2z$ on the unit disc and compute $|f|$ on the boundary. With $z = e^{i\theta}$,
$$|f(e^{i\theta})| = |e^{i\theta}|\,|e^{i\theta} - 2| = \sqrt{5 - 4\cos\theta}.$$

**Step 2.** This is largest when $\cos\theta = -1$, giving $\sqrt{9} = 3$ at $z = -1$, and smallest at $\theta = 0$, giving $1$ at $z = 1$.

**Step 3.** Check an interior point: $f(1/2) = 1/4 - 1 = -3/4$, so $|f| = 0.75 < 3$.

**Step 4.** Note $f(1) = -1$ has $|f| = 1$, which equals the boundary minimum but is interior; the theorem constrains the maximum, not the minimum. In fact $f$ has a zero at $z = 0$, so the minimum modulus inside is $0$.

**Answer.** $\max_{|z|\le 1}|f| = 3$, attained only at $z = -1$; $\min_{|z|\le1}|f| = 0$, attained at $z=0$.

**Check.** The zeros of $f$ are $z=0$ and $z=2$; only $z=0$ lies in the disc, and a zero is the interior minimum, consistent with the boundary maximum being strictly larger.

### Common mistake

Reporting the maximum of $|f|$ at the critical point of $f$ itself. The maximum of the modulus is a boundary phenomenon; $f'(z) = 2z-2$ vanishes at $z=1$, where $|f| = 1$ is the boundary minimum.
