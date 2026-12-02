# Area from three sides

## An area without a height

The usual area formula, \(\tfrac{1}{2} \cdot \text{base} \cdot \text{height}\), needs a height, and
three sides do not supply one. A triangle is still completely determined by its three sides,
though, so its area must be recoverable from them alone.

The bridge between the two facts is the law of cosines. It turns the sides into an angle, and the
angle turns one of the sides into a height.

## The semiperimeter

Heron's formula goes straight to the answer through the semiperimeter, \(s = (a+b+c)/2\), the
perimeter halved. Then

\(A = \sqrt{s(s-a)(s-b)(s-c)}\).

The three sides enter symmetrically, which matches the geometry: no side is the base and no vertex
is special. For a 13-14-15 triangle the semiperimeter is 21, and the product inside
the root is \(21 \cdot 8 \cdot 7 \cdot 6 = 7056\), whose square root is 84.

## Where the formula comes from

Each factor \(s-a\) is the excess of the semiperimeter over one side, and the product of the four
factors measures how much room the triangle has. When one side grows to the length of the other two
added together, the triangle flattens, one factor goes to zero, and so does the area.

The formula is worth reading as a distance between a triangle and a degenerate one. A triangle that
is nowhere near flat has a large product; a sliver has a product close to zero.

## Theorem (Heron's formula)

A triangle with sides $a, b, c$ and semiperimeter $s = (a+b+c)/2$ has area $\sqrt{s(s-a)(s-b)(s-c)}$.

## Proof

From the law of cosines, $\cos C = (a^2 + b^2 - c^2)/(2ab)$, and $\sin^2 C = 1 - \cos^2 C$ factors as $\frac{(a+b+c)(a+b-c)(a-b+c)(-a+b+c)}{4a^2b^2}$, which in terms of $s$ is $\frac{16s(s-a)(s-b)(s-c)}{4a^2b^2}$. The area $\frac12 ab\sin C$ then squares to $s(s-a)(s-b)(s-c)$, and taking the positive root gives the formula.

## Worked example

Find the area of the triangle with sides $5, 6, 7$.

**Step 1.** $s = 9$.

**Step 2.** The product is $9\cdot4\cdot3\cdot2 = 216$.

**Step 3.** The area is $\sqrt{216} = 6\sqrt6 \approx 14.697$.

**Answer.** The area is $6\sqrt6$ square units.

**Check.** The angle opposite $7$ has $\cos C = (25+36-49)/60 = 0.2$, so $\sin C = \sqrt{0.96}$ and the area is $\frac12\cdot5\cdot6\cdot\sqrt{0.96} = 15\sqrt{0.96} \approx 14.697$, agreeing.

### Counterexample

Heron's formula requires the sides to form a triangle, and the radicand turns negative otherwise. For sides $1, 2, 4$ the semiperimeter is $3.5$ and the product $3.5\cdot2.5\cdot1.5\cdot(-0.5)$ is negative, so no real area exists. This reflects the triangle inequality failing; a computation that takes the absolute value would invent a triangle that cannot exist.
