# The conjugate-root theorem

## Why the pairs appear

If a polynomial has real coefficients and \(a + bi\) is a root, then \(a - bi\) is also a root. The reason is that conjugation commutes with the arithmetic: conjugating every coefficient of an equation whose right-hand side is zero leaves the right-hand side at zero, and the coefficients do not change because they are real.

So the non-real roots of a real polynomial always arrive in pairs.

## Building the quadratic factor

The two roots together give a quadratic factor with real coefficients:

\[
(x - (a+bi))(x - (a-bi)) = x^2 - 2ax + (a^2 + b^2).
\]

For the roots \(3 + 4i\) and \(3 - 4i\) that is \(x^2 - 6x + 25\), so a coefficient of -6 on \(x\) and a constant of 25 come from them.

The factor is irreducible over the reals, which is why it cannot be split further by factoring.

## What it implies for odd degrees

A polynomial of odd degree with real coefficients always has at least one real root, because the non-real roots come in pairs and an odd count cannot be made of pairs alone. That is the argument behind the graph of every odd-degree polynomial crossing the axis at least once.

For even degrees no such guarantee exists: \(x^2 + 1\) has no real root at all, and its two roots form one conjugate pair.

## Theorem (conjugate pairs for real polynomials)

If $p$ has real coefficients and $p(z) = 0$ for a non-real $z$, then $p(\bar z) = 0$ as well. Consequently the non-real roots of a real polynomial occur in conjugate pairs and its non-real factors occur as conjugate pairs of quadratics.

## Proof

Conjugation fixes every real coefficient, and it respects sums and products: $\overline{u+v} = \bar u + \bar v$ and $\overline{uv} = \bar u \bar v$. Hence
$$\overline{p(z)} = \overline{a_nz^n + \cdots + a_0} = a_n\bar z^{\,n} + \cdots + a_0 = p(\bar z).$$
If $p(z)=0$ then $p(\bar z) = \overline{0} = 0$. Multiplying $(x-z)(x-\bar z) = x^2 - 2\operatorname{Re}(z)x + |z|^2$ gives a real quadratic factor.

## Worked example

**Step 1.** Take $p(x) = x^3 - 4x^2 + 9x - 10$ and test $x = 2$: $8 - 16 + 18 - 10 = 0$.

**Step 2.** Divide out $x-2$: $p(x) = (x-2)(x^2 - 2x + 5)$.

**Step 3.** The quadratic has discriminant $4 - 20 = -16$, so its roots are $1 \pm 2i$.

**Answer.** The roots are $2,\ 1+2i,\ 1-2i$, and $(x-(1+2i))(x-(1-2i)) = x^2 - 2x + 5$ is real.

**Check.** Substitute $x = 1+2i$: since $(1+2i)^2 = -3+4i$, we get $(-3+4i) - 2(1+2i) + 5 = (-3+4i) + (-2-4i) + 5 = 0$.

### Common mistake

Listing $1+2i$ as a root without its conjugate, which leaves a polynomial with non-real coefficients, or expecting an odd number of non-real roots in a real polynomial.
