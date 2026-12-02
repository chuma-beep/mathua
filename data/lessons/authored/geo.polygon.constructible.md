# Constructible polygons

A regular polygon is constructible with straightedge and compass exactly when its side count is a power of two times a product of distinct Fermat primes.

## The criterion

Gauss proved that \(n\) is constructible when \(n=2^{a}p_{1}\cdots p_{r}\) with distinct Fermat primes \(p_{i}\).

## The Fermat primes

Only five Fermat primes are known: 3, 5, 17, 257 and 65537.

## Small cases

The triangle, square, pentagon and hexagon are constructible; the regular heptagon is not.

To check your understanding, state the factorisation, list the known primes and check the triangle.

Constructibility is a number-theoretic condition on the side count.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Constructible polygons)

A regular n-gon is constructible with straightedge and compass exactly when n is a power of two times a product of distinct Fermat primes.

## Derivation

Constructibility corresponds to the degree of the cyclotomic extension being a power of two, and that degree is φ(n). Requiring φ(n) to be a power of two forces the prime factorisation stated.

## Worked example

Is a regular heptagon constructible? **Step 1.** 7 is prime but not Fermat, since 7 = 2³ − 1 is not of the form 2^(2^k)+1. **Step 2.** φ(7) = 6, not a power of two. **Step 3.** No construction exists. **Answer.** No. **Check.** The 17-gon is constructible because 17 is a Fermat prime, matching the criterion.
