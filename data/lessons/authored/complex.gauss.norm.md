# Norm in the Gaussian integers

The norm N(a+bi)=a^2+b^2 turns multiplication of Gaussian integers into multiplication of ordinary integers. It measures squared distance from the origin and decides which Gaussian integers are units or primes.

## Definition

The norm of \(z=a+bi\) is \(N(z)=z\bar z=a^{2}+b^{2}\). It is nonnegative and vanishes only at zero.

## Geometry

\(N(z)\) is the squared distance from the origin, so the Gaussian integers of norm one are the four points on the unit circle.

## Arithmetic

The norm is multiplicative, \(N(zw)=N(z)N(w)\), because conjugation reverses the order of a product.

To check your understanding, compute the norm from the parts, read the norm as squared distance and multiply two norms.

The norm is the bridge between Gaussian arithmetic and ordinary integer arithmetic.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compute $N(3 + 4i)$ and verify multiplicativity on $z = 3 + 4i$, $w = 1 - 2i$.

**Step 1.** $N(3 + 4i) = 3^2 + 4^2 = 25$.

**Step 2.** $N(1 - 2i) = 1 + 4 = 5$.

**Step 3.** $zw = (3 + 4i)(1 - 2i) = 3 - 6i + 4i - 8i^2 = 11 - 2i$, so $N(zw) = 121 + 4 = 125$.

**Answer.** $N(zw) = 25 \cdot 5 = 125$, agreeing with the direct computation.

**Check.** $25 \cdot 5 = 125$ exactly matches $11^2 + 2^2$, which is the multiplicativity statement.

## Theorem (Norm is multiplicative)

For $z, w \in \mathbb{Z}[i]$, $N(zw) = N(z)N(w)$, where $N(a + bi) = a^2 + b^2$.

## Derivation

$N(z) = z\bar z$, and conjugation is a ring homomorphism, so $N(zw) = zw\overline{zw} = z\bar z\, w\bar w = N(z)N(w)$. In coordinates this is the two-squares identity $(a^2 + b^2)(c^2 + d^2) = (ac - bd)^2 + (ad + bc)^2$, which is also the multiplicativity of the squared modulus. Since $N$ maps into the nonnegative integers and is multiplicative, it behaves like an absolute value, and it is what makes $\mathbb{Z}[i]$ a Euclidean domain.
