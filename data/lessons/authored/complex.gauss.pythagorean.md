# Pythagorean triples from squares

Squaring a+bi gives (a^2-b^2)+2abi, and its modulus gives a Pythagorean triple. Every primitive triple arises this way.

## Squaring

The square of \(a+bi\) has real part \(a^{2}-b^{2}\) and imaginary part \(2ab\), so its norm is \((a^{2}+b^{2})^{2}\).

## The triple

The legs are \(|a^{2}-b^{2}|\) and \(2ab\), and the hypotenuse is \(a^{2}+b^{2}\).

## Perimeter and hypotenuse

The perimeter is the sum of the two legs and the hypotenuse, and the hypotenuse is the norm of \(a+bi\).

To check your understanding, compute the real part, read the legs and sum the three sides.

One complex square produces one Pythagorean triple, with the norm as hypotenuse.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Generate the primitive Pythagorean triple from the Gaussian factorisation of $5 + 0i$ written as $(2+i)^2$.

**Step 1.** $(2 + i)^2 = 4 + 4i + i^2 = 3 + 4i$.

**Step 2.** Its norm is $N(3 + 4i) = 9 + 16 = 25 = 5^2$.

**Step 3.** Reading $3 + 4i$ as legs $3, 4$ and hypotenuse $5$ gives the triple $(3, 4, 5)$.

**Step 4.** Try $(3 + 2i)^2 = 9 + 12i - 4 = 5 + 12i$, giving $N = 25 + 144 = 169 = 13^2$, the triple $(5, 12, 13)$.

**Answer.** $(3,4,5)$ and $(5,12,13)$ both come from squaring a Gaussian integer of norm $5$ and $13$.

**Check.** $3^2 + 4^2 = 25 = 5^2$ and $5^2 + 12^2 = 169 = 13^2$.

## Theorem (Primitive triples come from squaring Gaussian integers)

Every primitive Pythagorean triple $(a, b, c)$ with $a$ odd arises uniquely as $a + bi = u(m + ni)^2$ with $m > n > 0$, $\gcd(m,n) = 1$ and $m \not\equiv n \pmod 2$, up to a unit $u$.

## Derivation

If $a^2 + b^2 = c^2$ then $(a + bi)(a - bi) = c^2$. In $\mathbb{Z}[i]$ the two factors are coprime when the triple is primitive, because a common Gaussian prime would divide $2a$ and $2b$; since $a$ is odd the only possible common factor is $1 + i$, excluded by primitivity. Coprime factors whose product is a square are themselves squares up to units, so $a + bi = u(m+ni)^2$. Expanding, $a = m^2 - n^2$, $b = 2mn$, $c = m^2 + n^2$, and the parity and coprimality conditions on $m, n$ are exactly what makes the triple primitive.
