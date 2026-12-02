# Arguments under multiplication

Multiplying complex numbers multiplies their moduli and adds their arguments. That single fact explains why multiplication rotates and scales the plane, and it is the bridge between the algebra and the geometry.

## Adding arguments

Write \(z = r_1(\cos\alpha + i\sin\alpha)\) and \(w = r_2(\cos\beta + i\sin\beta)\). Multiplying expands to \(r_1 r_2\) times the cosine and sine addition formulas, so the product has modulus \(r_1 r_2\) and argument \(\alpha + \beta\).

So \(z\) with argument \(300^\circ\) and \(w\) with argument \(90^\circ\) give a product with argument \(390^\circ\), which is the same direction as \(30^\circ\).

## Reducing modulo 360

Arguments are directions, so they are defined modulo \(360^\circ\) (or \(2\pi\)). Adding two arguments can leave the interval, and the answer is reduced: \(390^\circ\) becomes \(30^\circ\), and \(-450^\circ\) becomes \(270^\circ\).

The reduction is not a correction but part of the answer: the product's argument is the class of \(390^\circ\) modulo \(360^\circ\), and every representation of that class names the same direction.

## Powers and multiples

Applying the rule repeatedly gives \(\arg(z^n) = n\arg z\) modulo \(360^\circ\), which is De Moivre's theorem in geometric form. Squaring doubles the argument, cubing triples it, and the modulus is raised to the same power.

A consequence worth knowing: multiplying by a complex number of modulus one is exactly a rotation, and multiplying by one of modulus \(r\) is a rotation composed with a scaling by \(r\).

## Worked example

Compute $\arg[(1 + i)(-\sqrt3 + i)]$ exactly.

**Step 1.** $\arg(1 + i) = \pi/4$.

**Step 2.** $-\sqrt3 + i$ lies in the second quadrant with $\tan = -1/\sqrt3$, so its argument is $5\pi/6$.

**Step 3.** The arguments add: $\pi/4 + 5\pi/6 = 3\pi/12 + 10\pi/12 = 13\pi/12$.

**Step 4.** Reduce to the principal branch: $13\pi/12 - 2\pi = -11\pi/12$.

**Answer.** The principal argument is $-11\pi/12$.

**Check.** The product is $(1+i)(-\sqrt3 + i) = -\sqrt3 + i - \sqrt3 i + i^2 = (-\sqrt3 - 1) + (1 - \sqrt3)i$, both coordinates negative, so the third quadrant: $-11\pi/12$ lies in $(-\pi, -\pi/2)$. Consistent.

## Theorem (Argument arithmetic)

For $z, w \ne 0$, $\arg(zw) \equiv \arg z + \arg w \pmod{2\pi}$ and $\arg(z/w) \equiv \arg z - \arg w \pmod{2\pi}$.

## Derivation

Write $z = r_1(\cos\theta_1 + i\sin\theta_1)$ and $w = r_2(\cos\theta_2 + i\sin\theta_2)$. Expanding the product and using the addition formulas for sine and cosine gives $r_1r_2(\cos(\theta_1 + \theta_2) + i\sin(\theta_1 + \theta_2))$, so the product has argument $\theta_1 + \theta_2$. The congruence, rather than an equality, is essential: the principal branch wraps at $\pm\pi$, and any computation that forgets the wrap can be off by $2\pi$.
