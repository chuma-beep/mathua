# Area from complex coordinates

The signed area of a triangle is half the imaginary part of (b-a) times the conjugate of (c-a). Integer coordinates make the doubled area an integer.

## The formula

For vertices \(a,b,c\), twice the signed area is \(\operatorname{Im}\big((b-a)\overline{(c-a)}\big)\).

## Doubled area

With integer coordinates the determinant is an integer, so the doubled area avoids fractions.

## Collinearity

The three points are collinear exactly when the doubled area is zero.

To check your understanding, form the two differences, compute the determinant and set the area to zero.

A determinant in complex notation measures area and detects collinearity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (area of a polygon from its vertices as complex numbers)

For vertices $z_1,\dots,z_n$ taken counterclockwise, the area is
$$\text{Area}=\frac{1}{2}\operatorname{Im}\sum_{k=1}^{n}\overline{z_k}\,z_{k+1},\qquad z_{n+1}=z_1 .$$

## Proof

Write $z_k=x_k+iy_k$. Then $\overline{z_k}z_{k+1}=(x_k-iy_k)(x_{k+1}+iy_{k+1})$ has imaginary part $x_k y_{k+1}-y_k x_{k+1}$, which is exactly the signed cross product of consecutive vertices. The shoelace formula sums $\tfrac12(x_k y_{k+1}-y_k x_{k+1})$ over the closed polygon, so the imaginary part of the complex sum is twice the shoelace sum. Taking the imaginary part therefore recovers the area, and the orientation sign shows up as the sign of the result.

## Worked example

Take the triangle $z_1=0$, $z_2=3+i$, $z_3=1+2i$.

**Step 1.** Compute the three products.
$\overline{z_1}z_2=0$, $\overline{z_2}z_3=(3-i)(1+2i)=5+5i$, and $\overline{z_3}z_1=0$.

**Step 2.** Add them: $5+5i$, whose imaginary part is $5$.

**Step 3.** Halve it: Area $=\tfrac{5}{2}$.

**Answer.** The area is $5/2$ square units.

**Check.** Shoelace: $\sum x_k y_{k+1}=0\cdot1+3\cdot2+1\cdot0=6$ and $\sum y_k x_{k+1}=0\cdot3+1\cdot1+2\cdot0=1$, so the area is $\tfrac12\lvert 6-1\rvert=\tfrac52$. Agreement.

### Common mistake

Forgetting the conjugate. The sum $\sum z_k z_{k+1}$ is not real and its imaginary part is not the area. On this triangle $\sum z_k z_{k+1}=0+(3+i)(1+2i)+0=1+7i$, whose imaginary part $7$ is not $2\cdot\tfrac52$.
