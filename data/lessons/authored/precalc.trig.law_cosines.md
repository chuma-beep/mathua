# The law of cosines

The law of cosines relates the three sides of a triangle to one angle. It extends the Pythagorean theorem to triangles that are not right-angled.

## The rule

The square of a side equals the sum of the squares of the other two sides minus twice their product times the cosine of the included angle.

## Finding an angle

Rearrange the rule to isolate the cosine, then take the inverse cosine. The result lies between zero and pi.

## Right-triangle check

When the included angle is a right angle the cosine is zero and the rule reduces to the Pythagorean theorem.

To check your understanding, square the unknown side, rearrange for cosine and set the angle to a right angle.

The angle in the formula must be the one between the two sides being multiplied.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (law of cosines)

In a triangle with sides $a,b,c$ and angle $C$ between $a$ and $b$,
$$c^2=a^2+b^2-2ab\cos C.$$

## Proof

Put $C$ at the origin, one side along the $x$-axis: the vertices are $(0,0)$, $(b,0)$ and $(a\cos C,a\sin C)$. The distance between the last two is
$$c^2=(a\cos C-b)^2+(a\sin C)^2=a^2\cos^2C-2ab\cos C+b^2+a^2\sin^2C,$$
and $\cos^2C+\sin^2C=1$ gives the claim. When $C=90^\circ$ the cosine vanishes and Pythagoras is recovered.

## Worked example

Let $a=5$, $b=7$ and $C=60^\circ$. Find $c$.

**Step 1.** $c^2=25+49-2\cdot5\cdot7\cdot\frac12=74-35=39$.

**Step 2.** $c=\sqrt{39}\approx 6.2450$.

**Answer.** $c\approx 6.245$.

**Check.** The angle opposite $a$ satisfies $\cos A=\frac{b^2+c^2-a^2}{2bc}=\frac{49+39-25}{2\cdot7\cdot6.245}=\frac{63}{87.43}\approx 0.7206$, so $A\approx 43.9^\circ$; then $B\approx 76.1^\circ$, and $A+B+C=180^\circ$.

### Common mistake

Using $c^2=a^2+b^2+2ab\cos C$. The sign matters: with a plus the formula gives $109$ and $c\approx10.44$, longer than either given side, which is impossible for a $60^\circ$ angle opposite $c$.
