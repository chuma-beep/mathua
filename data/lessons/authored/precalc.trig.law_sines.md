# The law of sines

In any triangle the ratio of a side to the sine of its opposite angle is the same for all three sides. The common ratio is twice the circumradius.

## The rule

Side a over sine A equals side b over sine B equals side c over sine C, with each side opposite its named angle.

## The ambiguous case

When two sides and a non-included angle are given, the sine can produce two possible angles. Check whether the supplementary angle also fits the triangle.

## Circumference

The common ratio equals twice the circumradius, which links the rule to the circle through all three vertices.

To check your understanding, pair side and angle, find the sine and use the common ratio.

Pair each side with the angle opposite it, never with an adjacent angle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (law of sines)

In a triangle with angles $A,B,C$ opposite sides $a,b,c$,
$$\frac{a}{\sin A}=\frac{b}{\sin B}=\frac{c}{\sin C}=2R,$$
where $R$ is the circumradius.

## Proof

The area is $\frac12 ab\sin C$ and also $\frac12 ac\sin B$ and $\frac12 bc\sin A$, since each is two sides times the sine of the included angle. Equating the first two gives $b\sin C=c\sin B$, that is $\frac{b}{\sin B}=\frac{c}{\sin C}$; the remaining equality is the same argument. For $2R$, drop the altitude from a vertex of the inscribed triangle: the angle subtended by a chord of length $a$ at the circumference equals $A$, so the chord is $2R\sin A$.

## Worked example

Given $A=40^\circ$, $B=60^\circ$ and $a=7$, find $b$.

**Step 1.** $C=180^\circ-40^\circ-60^\circ=80^\circ$.

**Step 2.** $\frac{b}{\sin 60^\circ}=\frac{7}{\sin 40^\circ}$, so $b=7\cdot\frac{\sin 60^\circ}{\sin 40^\circ}=7\cdot\frac{0.866025}{0.642788}\approx 9.430$.

**Answer.** $b\approx 9.430$.

**Check.** The side opposite the larger angle must be longer: $60^\circ>40^\circ$ and $9.430>7$, as required.

### Common mistake

Pairing each side with the wrong angle, for example $\frac{a}{\sin B}$. A side belongs to the angle opposite it, so $a$ goes with $A$; mixing the pairs produces a number that fails the larger-angle-larger-side check.
