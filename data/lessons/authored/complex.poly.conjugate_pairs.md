# Conjugate pairs

A real polynomial has nonreal roots in conjugate pairs, so their number is even.

## The pairing

If \(p\) has real coefficients and \(p(z)=0\), then \(p(\bar z)=\overline{p(z)}=0\) as well.

## Counting

Nonreal roots therefore come in pairs, and the count of nonreal roots is even.

## Odd degree

An odd-degree real polynomial has at least one real root, because the nonreal roots cannot account for the odd degree alone.

To check your understanding, conjugate a root, count nonreal roots and use the degree parity.

Complex conjugation pairs the nonreal roots of every real polynomial.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (real polynomials have conjugate zeros of equal multiplicity)

Let $p$ have real coefficients. If $p(w) = 0$ then $p(\bar w) = 0$, and the multiplicities agree.

## Proof

Conjugating $p(w) = \sum a_k w^k = 0$ and using $\overline{a_k} = a_k$ gives $\sum a_k \bar w^k = \overline{0} = 0$, so $\bar w$ is a root. For multiplicity, write $p(z) = (z-w)^m q(z)$ with $q(w) \ne 0$. Conjugating the identity as a polynomial identity (coefficients of the left side are the conjugates, and $p$ is real) gives $p(z) = (z-\bar w)^m \bar q(z)$ with $\bar q(\bar w) = \overline{q(w)} \ne 0$, so the multiplicity at $\bar w$ is also $m$.

## Worked example

Factor $p(z) = z^4 + 4$ over the reals.

**Step 1.** The roots of $z^4 = -4$ are $1+i$, $1-i$, $-1+i$, $-1-i$ (moduli $\sqrt2$, arguments $\pi/4 + k\pi/2$).

**Step 2.** Pair conjugates: $(z-(1+i))(z-(1-i)) = z^2 - 2z + 2$ and $(z-(-1+i))(z-(-1-i)) = z^2 + 2z + 2$.

**Step 3.** $z^4+4 = (z^2-2z+2)(z^2+2z+2)$.

**Answer.** $(z^2-2z+2)(z^2+2z+2)$.

**Check.** Multiply: $z^4 + 2z^3 + 2z^2 - 2z^3 - 4z^2 - 4z + 2z^2 + 4z + 4 = z^4 + 4$.

### Common mistake

Concluding that a real polynomial cannot have non-real roots "because the coefficients are real". It can: the roots simply occur in conjugate pairs, which is why the real factorisation uses irreducible quadratics rather than linears.
