# Real Integrals by Residues

## Contour and residues

Residues evaluate many definite integrals of real functions by closing the integration path with a complex contour. The real integral becomes one piece of a closed contour, and the residue theorem replaces the contour integral by a sum over enclosed singularities. The remaining pieces must tend to zero or be computable.

The standard rational case integrates a function of x over the whole real line. Close the contour with a large semicircle in the upper half-plane. If the degree of the denominator exceeds the degree of the numerator by at least two, the semicircle contribution vanishes as the radius grows, so the real integral equals two pi i times the sum of residues in the upper half-plane.

Trigonometric integrals over a full period use the unit circle instead. Substitute z on the unit circle, write cosine and sine in terms of z, and convert the real integral into a contour integral around the circle. The residues inside the unit disc then determine the answer, and the orientation is counterclockwise.

## Rational integrands

For an integrand with real coefficients, the poles occur in conjugate pairs. Only the upper half-plane poles contribute when the contour is closed above, and the lower half-plane poles would contribute if the contour were closed below with the opposite orientation. Choosing the half-plane consistently avoids sign errors.

A pole on the real axis is not enclosed by either semicircle in the usual limit. Such an integral is interpreted as a principal value, and the contour is indented around the pole. The indentation contributes half a residue, a detail that is easy to miss. Problems that avoid real poles are safer for a first pass.

Before computing residues, check that the denominator has no real zeros and that the decay condition holds. If the numerator and denominator have the same degree, the large semicircle does not vanish, and the integral may diverge or require a different method. Partial fractions can sometimes reduce the problem to simpler pieces.

## Choosing the contour

The contour should enclose the singularities you want and avoid the singularities you do not want. A semicircle is natural for the real line, a circle for a periodic integrand, and a rectangle for integrals involving exponentials or hyperbolic functions. The choice is guided by the decay of the integrand in different directions.

Exponential factors require Jordan's lemma. If the integrand contains e to the i a z with a positive, the upper half-plane is the correct side because the exponential decays there. For a negative frequency, close below. The lemma controls the semicircle even when the rational factor decays only like one over the modulus.

After closing the contour, write the real integral as the contour integral minus the other pieces. Estimate each remaining piece and show that it tends to zero. The residue sum then gives the answer. Checking the estimate is not optional, because a contour that does not vanish leads to a wrong value even if the residues are computed correctly.

## Theorem (rational integrals over the real line)

Let $R(x) = P(x)/Q(x)$ be a rational function with $\deg Q \ge \deg P + 2$ and no real poles. Then
$$\int_{-\infty}^{\infty} R(x)\,dx = 2\pi i \sum_{\operatorname{Im} a_k > 0} \operatorname{Res}(R, a_k).$$

## Proof

Close the contour with the upper semicircle $\Gamma_R$ of radius $R$. For large $R$, $\Gamma_R$ encloses every pole in the upper half-plane, so the residue theorem gives
$$\int_{-R}^{R} R(x)\,dx + \int_{\Gamma_R} R\,dz = 2\pi i \sum_{\operatorname{Im} a_k>0}\operatorname{Res}(R,a_k).$$
The degree condition gives $|R(z)| \le C/|z|^2$ for large $|z|$, so $\left|\int_{\Gamma_R} R\,dz\right| \le \pi R \cdot C/R^2 \to 0$.

## Worked example

Compute $\displaystyle\int_{-\infty}^{\infty}\frac{dx}{1+x^2}$.

**Step 1.** The only pole is at $z = i$, in the upper half-plane, and it is simple.

**Step 2.** $\operatorname{Res}\!\left(\frac{1}{1+z^2}, i\right) = \frac{1}{2i}\Big|_{z=i} = \frac{1}{2i}$.

**Step 3.** The integral is $2\pi i \cdot \frac{1}{2i} = \pi$.

**Answer.** $\pi$.

**Check.** $\int_{-R}^{R} dx/(1+x^2) = 2\arctan R \to \pi$.

### Common mistake

Applying the rule when the degrees are equal, as in $\int dx/(1+x)$: the arc integral no longer vanishes and the improper integral diverges. A principal value is not the same object as a convergent integral.
