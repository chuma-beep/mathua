# The fundamental theorem for complex polynomials

Every nonconstant polynomial with complex coefficients has a root, so degree n counts n roots with multiplicity.

## Statement

A polynomial of degree \(n\ge1\) factors into \(n\) linear factors over the complex numbers.

## Counting roots

The number of roots counted with multiplicity equals the degree, so a quintic always has five roots in some sense.

## Multiplicity

A repeated root contributes one factor per repetition, and those repetitions add up to the degree.

To check your understanding, state the factorisation, count with multiplicity and read a repeated factor.

The complex numbers are algebraically closed, and degree measures the full root count.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (fundamental theorem of algebra)

Every nonconstant polynomial with complex coefficients has at least one complex root; consequently a degree $n$ polynomial factors as $a_n\prod_{k=1}^n (z - r_k)$.

## Proof

Let $p$ be nonconstant and suppose $p(z) \ne 0$ for all $z$. Then $1/p$ is entire. Since $|p(z)| \to \infty$ as $|z| \to \infty$, the function $1/p$ is bounded, so by Liouville's theorem it is constant, which forces $p$ constant — a contradiction. Applying the result to $p$ and then to the quotient by $(z-r_1)$ repeatedly yields the full factorisation.

## Worked example

Factor $p(z) = z^3 - 1$ completely and locate its roots.

**Step 1.** $z = 1$ is a root, so divide: $z^3-1 = (z-1)(z^2+z+1)$.

**Step 2.** The quadratic has roots $\dfrac{-1 \pm \sqrt{1-4}}{2} = -\dfrac12 \pm \dfrac{\sqrt3}{2}i$.

**Step 3.** These are $e^{2\pi i/3}$ and $e^{-2\pi i/3}$, so $p(z) = (z-1)(z-e^{2\pi i/3})(z-e^{-2\pi i/3})$.

**Answer.** $z^3-1 = (z-1)\left(z - e^{2\pi i/3}\right)\left(z - e^{-2\pi i/3}\right)$.

**Check.** Sum of roots $1 + 2\cos(2\pi/3) = 1 - 1 = 0$, matching the vanishing $z^2$ coefficient.

### Common mistake

Believing the theorem guarantees distinct roots. $p(z) = (z-1)^3$ has one root of multiplicity three; the theorem counts roots with multiplicity, not distinct values.
