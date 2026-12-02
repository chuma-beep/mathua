# Spiral similarities

A spiral similarity multiplies by a complex constant, scaling by its modulus and rotating by its argument.

## The multiplier

The map \(z\mapsto \lambda z+\mu\) sends every segment to a similar segment, with scale \(|\lambda|\) and turn \(\arg\lambda\).

## Ratio and angle

For two segments \(ab\) and \(cd\), the multiplier is \((d-c)/(b-a)\). Its modulus is the length ratio and its argument is the turn.

## Composition

Composing two spiral similarities multiplies the scale factors and adds the angles.

To check your understanding, read the scale, form the quotient and multiply the scales.

One complex multiplier carries both the scale and the rotation of a similarity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a similarity is a spiral similarity)

The map $z\mapsto az+b$ with $a\ne1$ is a rotation by $\arg a$, a scaling by $\lvert a\rvert$, and a translation; it has the unique fixed point $z^{*}=b/(1-a)$ and equals $z\mapsto z^{*}+a(z-z^{*})$.

## Proof

Solve $az+b=z$: $(1-a)z=b$, so $z^{*}=b/(1-a)$ exists and is unique because $a\ne1$. Subtracting, $az+b-z^{*}=a(z-z^{*})$ after substituting $b=z^{*}(1-a)$, which is exactly a rotation and scaling about $z^{*}$.

## Worked example

Take $a=\tfrac{1+i}{2}$ and $b=1$.

**Step 1.** Fixed point: $1-a=\tfrac12-\tfrac12 i$, so $z^{*}=1/(\tfrac12-\tfrac12 i)=\dfrac{2}{1-i}=1+i$.

**Step 2.** Scale $\lvert a\rvert=\tfrac{\sqrt2}{2}\approx0.7071$ and rotation $\arg a=45^{\circ}$.

**Answer.** The map spirals inward by $\tfrac{\sqrt2}{2}$ and turns $45^{\circ}$ about $1+i$.

**Check.** Apply the map to the fixed point: $a(1+i)+1=\tfrac{1+i}{2}(1+i)+1=\tfrac{(1+i)^{2}}{2}+1=\tfrac{2i}{2}+1=1+i$. Agreement.

### Common mistake

Calling any map with complex $a$ a rotation. A rotation has $\lvert a\rvert=1$; here $\lvert a\rvert=\tfrac{\sqrt2}{2}$ shrinks lengths, so the map is a spiral, not a rotation.
