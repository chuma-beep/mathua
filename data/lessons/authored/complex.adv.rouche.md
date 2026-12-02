# Rouché's theorem

Rouché's theorem counts the zeros of a sum by comparing the two terms on a contour.

## Compare two functions on a contour

On the contour, one term must be strictly smaller than the other. Then the sum has the same number of zeros inside as the dominant term. The comparison is an inequality on the boundary, not inside.

## Count zeros

Count the zeros of the dominant term inside the contour. That count is also the count for the sum. Multiplicity is counted with the same multiplicity.

## Apply the conclusion

Rouché's theorem turns a hard zero count into an easier one. It is often used to locate zeros in an annulus or a half-plane. The contour must avoid the zeros of the dominant term.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Rouché)

Let $f$ and $g$ be analytic inside and on a closed contour $\gamma$, with $|g(z)| < |f(z)|$ for every $z$ on $\gamma$. Then $f$ and $f+g$ have the same number of zeros inside $\gamma$, counted with multiplicity.

## Proof

On $\gamma$ we have $|g/f| < 1$, so the closed curve $\Gamma(t) = 1 + g(\gamma(t))/f(\gamma(t))$ lies in the disc of centre $1$ and radius $1$, hence never winds around $0$: its winding number about the origin is $0$.

The argument principle applied to $f+g$ and to $f$ gives
$$N_{f+g} - N_f = \frac{1}{2\pi i}\oint_\gamma \frac{(f+g)'}{f+g} - \frac{1}{2\pi i}\oint_\gamma \frac{f'}{f} = \frac{1}{2\pi i}\oint_\gamma \frac{\Gamma'}{\Gamma} = \operatorname{wind}(\Gamma, 0) = 0 .$$
So the zero counts agree.

## Worked example

**Step 1.** Let $p(z) = z^4 + 5z + 3$ and ask how many zeros lie in $|z| < 1$. Choose $f(z) = 5z$ and $g(z) = z^4 + 3$, so $p = f+g$.

**Step 2.** On $|z| = 1$,
$$|f(z)| = 5, \qquad |g(z)| \le |z|^4 + 3 = 4 .$$
The strict inequality $4 < 5$ holds, so Rouché applies.

**Step 3.** $f(z) = 5z$ has exactly one zero inside the disc, at $z = 0$, with multiplicity $1$.

**Step 4.** Since $p$ has degree $4$ and only one zero inside $|z|<1$, the other three lie in $|z| \ge 1$.

**Answer.** Exactly $1$ zero inside the unit disc.

**Check.** No zero lies on the circle: there $|z^4+3| \le 4 < 5 = |5z|$, so $p = 5z + (z^4+3) \ne 0$ on $|z| = 1$, and the count inside plus outside totals $4$.

### Common mistake

Choosing the dominant term only near the centre of the region where the zeros are expected. Rouché's inequality is tested on the contour, and it is the contour that decides the count.
