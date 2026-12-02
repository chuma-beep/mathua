# The Fundamental Theorem of Algebra

## The Statement

The fundamental theorem of algebra says that every nonconstant polynomial with complex coefficients has at least one complex root. Applying the theorem repeatedly shows that a polynomial of degree n has exactly n roots when they are counted with multiplicity, and it factors completely into n linear factors over the complex numbers. The result is existence, not a method: it guarantees a root without saying how to find it.

## Real and Complex Roots

Real polynomials have coefficients that are real numbers, and their nonreal roots occur in conjugate pairs. If a + bi is a root, then a - bi is also a root. This pairing means the nonreal roots contribute an even count, so a real polynomial of odd degree must have at least one real root. It also means a cubic with one real root has a conjugate pair of complex roots, and its real factorisation is linear times an irreducible quadratic.

## Consequences

Multiplicity is the number of times a linear factor repeats. A root of multiplicity two counts twice in the degree count and produces a double factor. The theorem therefore explains why a degree-three polynomial cannot have four roots and why a degree-two polynomial with no real roots still has two complex roots. Finding the roots is a separate problem that uses factoring, the quadratic formula, the rational root theorem or numerical methods, but the count is settled in advance.

## Theorem (the fundamental theorem of algebra)

Every nonconstant polynomial with complex coefficients has a complex root, hence factors completely as $a_n\prod_{k=1}^n(x-r_k)$ with $n$ roots counted with multiplicity. If the coefficients are real, non-real roots occur in conjugate pairs.

## Proof

A nonconstant polynomial is a nonconstant entire function, and $|p(z)|\to\infty$ as $|z|\to\infty$, so $|p|$ attains a minimum at some $z_0$. If $p(z_0)\neq0$, expanding $p$ about $z_0$ gives $p(z_0+w)=p(z_0)(1+cw^m+\cdots)$ with $c\neq0$ and $m\ge1$, and a small $w$ chosen so that $cw^m$ points opposite to $1$ reduces $|p|$, a contradiction. Hence $p(z_0)=0$; dividing by $x-z_0$ and iterating gives the factorisation. For real coefficients, conjugating $p(r)=0$ gives $p(\bar r)=0$.

## Worked example

Factor $x^2+4$ over the complex numbers.

**Step 1.** The roots solve $x^2=-4$, so $x=\pm2i$.

**Step 2.** Hence $x^2+4=(x-2i)(x+2i)$.

**Step 3.** The pair is conjugate, as real coefficients require.

**Answer.** $(x-2i)(x+2i)$.

**Check.** Expanding gives $x^2-4i^2=x^2+4$.

### Common mistake

Concluding a real polynomial has no roots because its graph misses the axis; it has complex roots, in conjugate pairs.
