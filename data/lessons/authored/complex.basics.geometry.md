# Distance in the complex plane

The modulus \(|z - w|\) is the distance between two complex numbers, because subtracting represents the displacement from \(w\) to \(z\), and the modulus measures its length. The complex plane then inherits every tool Euclidean geometry has.

## Differences as displacements

Subtracting complex numbers subtracts the parts, so \(z - w\) is the vector from \(w\) to \(z\). That vector does not depend on the origin: moving both points by the same amount leaves the difference unchanged.

This is why distance problems are written as moduli. The midpoint of two points is \((z + w)/2\), and the displacement from the midpoint to either point has modulus half the distance.

## The modulus of a difference

With \(z = a + bi\) and \(w = c + di\), the difference is \((a-c) + (b-d)i\) and its modulus is \(\sqrt{(a-c)^2 + (b-d)^2}\), which is the distance formula of the plane.

Between \(1 + 2i\) and \(4 + 6i\): the difference is \(3 + 4i\), and \(|3+4i| = \sqrt{9 + 16} = 5\). The coordinates \((3,4)\) are the legs of a right triangle whose hypotenuse is the distance.

## Recognising triples

When the coordinate differences are a Pythagorean triple, the distance is an integer and the arithmetic is exact. Triples like \((3,4,5)\), \((6,8,10)\), \((5,12,13)\) and their sign changes cover most textbook cases.

The sign changes do not matter, because the modulus squares each component. That is worth stating explicitly: \(|3 + 4i| = |3 - 4i| = |-3 - 4i| = 5\).

## Worked example

Interpret the map $f(z) = (1 + i)z + (2 - i)$ geometrically and find the image of the unit circle.

**Step 1.** $1 + i = \sqrt2 e^{i\pi/4}$: scale by $\sqrt2$ and rotate by $\pi/4$.

**Step 2.** Translation by $2 - i$ moves the centre from $0$ to $2 - i$.

**Step 3.** The unit circle has radius $1$, so its image is a circle of radius $\sqrt2$ centred at $2 - i$.

**Answer.** The image is $\{w : |w - (2 - i)| = \sqrt2\}$.

**Check.** Take $z = 1$: $f(1) = 3 + 0i$? Compute $(1+i) + 2 - i = 3$, and $|3 - (2-i)| = |1 + i| = \sqrt2$. Take $z = i$: $f(i) = i - 1 + 2 - i = 1$, and $|1 - (2-i)| = |-1+i| = \sqrt2$. Two points confirm the radius.

## Derivation

Every map $z \mapsto az + b$ with $a \ne 0$ is a similarity: multiplication by $a = re^{i\theta}$ is the composition of the dilation $z \mapsto rz$ and the rotation $z \mapsto e^{i\theta}z$, both of which preserve angles and multiply all lengths by a constant, and translation preserves distances exactly. Consequently circles map to circles, lines to lines, and the ratio of any two lengths is preserved. The map is orientation preserving when $\theta$ is measured positively, and it is the general form of a direct similarity of the plane.
