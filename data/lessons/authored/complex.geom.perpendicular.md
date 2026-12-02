# Perpendicularity conditions

Two vectors are perpendicular when their dot product vanishes, and parallel when their determinant vanishes.

## Dot product

For \(u=a+bi\) and \(v=c+di\), the dot product is \(ac+bd\), the real part of \(u\bar v\).

## Determinant

The determinant \(ad-bc\), the imaginary part of \(u\bar v\), measures the signed area of the parallelogram.

## Right angles

Perpendicularity is the vanishing of the dot product, which in complex form is \(\operatorname{Re}(u\bar v)=0\).

To check your understanding, multiply the real parts, cross multiply and test the dot product.

Real and imaginary parts of one product test perpendicularity and parallelism.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (perpendicularity is a vanishing real part)

Nonzero vectors $z$ and $w$ are perpendicular exactly when $\operatorname{Re}(\overline z w)=0$.

## Proof

$\operatorname{Re}(\overline z w)=\operatorname{Re}\bigl((x_z-iy_z)(x_w+iy_w)\bigr)=x_zx_w+y_zy_w$, which is the Euclidean dot product of the two real vectors. Perpendicularity is exactly the vanishing of the dot product, so the criterion holds.

## Worked example

Decide whether $z=2+i$ and $w=1-2i$ are perpendicular.

**Step 1.** $\overline z w=(2-i)(1-2i)=2-4i-i+2i^{2}=0-5i$.

**Step 2.** The real part is $0$.

**Answer.** They are perpendicular.

**Check.** The dot product of $(2,1)$ and $(1,-2)$ is $2-2=0$. Agreement.

### Common mistake

Using $\operatorname{Im}(\overline z w)=0$ instead. That condition says the vectors are parallel, since the imaginary part is the two-dimensional cross product, which vanishes exactly for parallel vectors.
