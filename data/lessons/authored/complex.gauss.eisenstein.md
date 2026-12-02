# Eisenstein integers

Eisenstein integers are a+bω with ω^3=1 and 1+ω+ω^2=0. Their norm is a^2-ab+b^2 and there are six units.

## The ring

\(\omega=e^{2\pi i/3}\) satisfies \(\omega^{2}+\omega+1=0\), so the Eisenstein integers form a triangular lattice.

## The norm

The norm of \(a+b\omega\) is \(a^{2}-ab+b^{2}\), the squared distance to the origin in that lattice.

## Units and primes

The six units are \(\pm1,\pm\omega,\pm\omega^{2}\). The ring is Euclidean, so it has unique factorisation up to units.

To check your understanding, use the cube-root relation, compute the norm and count the units.

The Eisenstein integers repeat the Gaussian story on a triangular lattice.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

In $\mathbb{Z}[\omega]$ with $\omega = e^{2\pi i/3}$, compute $N(2 + \omega)$ and factor $7$.

**Step 1.** Using $\omega^2 + \omega + 1 = 0$, the norm is $N(a + b\omega) = a^2 - ab + b^2$.

**Step 2.** $N(2 + \omega) = 4 - 2 + 1 = 3$.

**Step 3.** $7 \equiv 1 \pmod 3$, so $7$ should split: $7 = (3 + \omega)(3 + \omega^2)$.

**Step 4.** Check $N(3+\omega) = 9 - 3 + 1 = 7$.

**Answer.** $N(2+\omega) = 3$ and $7 = (3+\omega)(3+\omega^2)$, with both factors of norm $7$.

**Check.** $(3+\omega)(3+\omega^2) = 9 + 3(\omega + \omega^2) + \omega^3 = 9 - 3 + 1 = 7$, using $\omega + \omega^2 = -1$ and $\omega^3 = 1$.

## Theorem (Eisenstein integers are Euclidean)

$\mathbb{Z}[\omega]$ is a Euclidean domain with norm $a^2 - ab + b^2$, has six units $\{\pm1, \pm\omega, \pm\omega^2\}$, and a rational prime $p$ splits when $p \equiv 1 \pmod 3$, is inert when $p \equiv 2 \pmod 3$, and ramifies when $p = 3$.

## Derivation

The norm is the squared distance from the origin in the triangular lattice spanned by $1$ and $\omega$, and the fundamental parallelogram of that lattice is a $60°$ rhombus whose covering radius is less than $1$, so the rounding argument for $\mathbb{Z}[i]$ carries over and gives a Euclidean function. Units are the elements of norm $1$, which are the six lattice points on the unit circle, the sixth roots of unity. The splitting law follows from $p = a^2 - ab + b^2$ having a solution exactly when $-3$ is a quadratic residue modulo $p$, which by quadratic reciprocity happens exactly for $p \equiv 1 \pmod 3$; $p = 3$ divides the discriminant $-3$, which is ramification.
