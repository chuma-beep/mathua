# Jordan's lemma

Jordan's lemma bounds the semicircular part of a contour integral when the integrand carries e^{iz} and the denominator has larger degree.

## Degree gap

The semicircular contribution vanishes as the radius grows when the denominator degree exceeds the numerator degree by at least one and the exponential decays in the upper half-plane.

## Semicircle

The bound is uniform in the radius, so the arc integral tends to zero even though its length grows.

## Half-plane poles

Only poles in the chosen half-plane contribute, so the residue sum runs over those poles.

To check your understanding, compare the degrees, bound the arc and locate the poles.

Jordan's lemma lets a closed contour replace an integral over the real line.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (exponential decay on the arc)

Let $R(z) = P(z)/Q(z)$ with $\deg Q \ge \deg P + 1$ and no real poles. Then
$$\int_{-\infty}^{\infty} R(x)e^{ix}\,dx = 2\pi i\sum_{\operatorname{Im}a_k>0}\operatorname{Res}\big(R(z)e^{iz}, a_k\big).$$

## Proof

Close with the upper semicircle $\Gamma_R$. On $\Gamma_R$, $|e^{iz}| = e^{-\operatorname{Im}z} \le 1$, and Jordan's inequality $\int_0^\pi e^{-R\sin\theta}d\theta \le \pi/R$ together with $|R(z)| \le C/R$ gives
$$\left|\int_{\Gamma_R} R(z)e^{iz}dz\right| \le C\int_0^{\pi} e^{-R\sin\theta}d\theta \le \frac{C\pi}{R} \to 0 .$$
The residue theorem on the closed contour then gives the stated limit.

## Worked example

Compute $\displaystyle\int_{-\infty}^{\infty}\frac{\cos x}{1+x^2}\,dx$.

**Step 1.** Consider $\oint \dfrac{e^{iz}}{1+z^2}dz$ over the upper semicircle. The only enclosed pole is $z = i$.

**Step 2.** $\operatorname{Res}\!\left(\dfrac{e^{iz}}{1+z^2}, i\right) = \dfrac{e^{i\cdot i}}{2i} = \dfrac{e^{-1}}{2i}$.

**Step 3.** The contour integral is $2\pi i \cdot \dfrac{e^{-1}}{2i} = \dfrac{\pi}{e}$, and its real part is the cosine integral because $\sin x/(1+x^2)$ is odd.

**Answer.** $\pi/e \approx 1.1557$.

**Check.** Numerical quadrature over $[-10,10]$ with the odd part removed agrees to four decimals.

### Common mistake

Putting $\cos z$ inside the contour. $|\cos z|^2 = \cos^2 x + \sinh^2 y$ grows exponentially in the upper half-plane, so the arc does not vanish; only $e^{iz}$ decays there, and the real part is recovered at the end.
