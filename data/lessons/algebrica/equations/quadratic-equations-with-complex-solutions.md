> Content sourced from [Algebrica](https://algebrica.org/quadratic-equations-with-complex-solutions/), CC BY-NC 4.0

## Real and complex solutions

The nature of the solutions of a [quadratic equation](<../quadratic-equations/>) is determined entirely by the sign of the discriminant \(\Delta = b^2 - 4ac\), which appears under the radical in the [quadratic formula](<../quadratic-formula/>):

\[x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}\]

When \(\Delta > 0\), the equation has two distinct real solutions. When \(\Delta = 0\), the two solutions coincide and the equation has a unique real root, counted with multiplicity two. When \(\Delta < 0\), the square root of a negative number is involved, and the equation has no real solutions. It does, however, admit exactly two solutions in the field of [complex numbers](<../complex-numbers-introduction/>), and these always appear as a conjugate pair.


By the [Fundamental Theorem of Algebra](<../roots-of-a-polynomial/>), a [polynomial](<../polynomials/>) equation of degree \(n\) has exactly \(n\) roots in \(\mathbb{C}\), counted with multiplicity. Applied to the quadratic case, this guarantees that every equation of the form \(ax^2 + bx + c = 0\) has exactly two roots in \(\mathbb{C}\), regardless of the sign of the discriminant.


Recall that given a complex number \(z = a + bi\), its [conjugate](<../complex-numbers-introduction/>) is defined as the following.

\[\overline{z} = a - bi\]

The number \(\overline{z}\) is represented in the Gaussian plane by the point symmetric to \(z\) with respect to the \(x\)-axis.

![](/diagrams/algebrica/quad-eq-complex-roots.png)

##### This geometric interpretation highlights how conjugate roots naturally arise when solving quadratic equations with negative discriminant, providing a visual link between algebraic expressions and their representation in the complex plane.

Every quadratic equation can be solved, regardless of whether its discriminant is positive, zero, or negative. When the discriminant happens to be negative, the equation simply has no real roots. However, it still possesses two legitimate solutions within the [complex number](<../complex-numbers-introduction/>) system. These solutions always arise as a pair of complex conjugates, reflecting the fundamental structure of quadratic equations in the complex plane.

## Complex conjugate roots

If the coefficients \(a\), \(b\), and \(c\) are [real](<../properties-of-real-numbers/>), the complex roots of the quadratic equation \(ax^2 + bx + c = 0\) always occur in conjugate pairs. Specifically, if \(z \in \mathbb{C}\) is a solution, then \(\overline{z}\) is also a solution. This result follows directly from the properties of complex conjugation with respect to arithmetic operations.

Suppose \(az^2 + bz + c = 0\). Taking the conjugate of both sides yields the following:

\[\overline{az^2 + bz + c} = \overline{0}\]

Since conjugation distributes over sums and products, and since every real number coincides with its own conjugate, it follows that \(\overline{a} = a\), \(\overline{b} = b\), and \(\overline{c} = c\). The left-hand side therefore reduces to the following.

\[a\overline{z}^2 + b\overline{z} + c = 0\]

This is the original equation evaluated at \(\overline{z}\), which is therefore a root of the same equation.

## Example 1

Solve the quadratic equation:

\[x^2 + 4x + 5 = 0\]

The equation is already in standard form \(ax^2 + bx + c = 0\), with coefficients \(a = 1\), \(b = 4\), and \(c = 5\). Substituting into the [quadratic formula](<../quadratic-formula/>) yields the following.

\[x_{1,2} = \frac{-4 \pm \sqrt{4^2 - 4 \cdot 1 \cdot 5}}{2 \cdot 1}\]

The discriminant is negative:

\[\Delta = 16 - 20 = -4\]

Since \(\Delta < 0\), the equation admits no real solutions. Proceeding with the quadratic formula and writing \(\sqrt{-4} = 2i\):

\[x_{1,2} = \frac{-4 \pm 2i}{2}\]

Simplifying, the two complex conjugate solutions are the following.

\[x_1 = -2 + i \qquad x_2 = -2 - i\]

## Example 2

The following example illustrates the case in which the discriminant is negative and the coefficients are not all integers, requiring an additional simplification step before the solutions can be expressed in standard complex form.

\[3x^2 - 2x + 4 = 0\]

The equation is in standard form with coefficients \(a = 3\), \(b = -2\), and \(c = 4\). Substituting into the [quadratic formula](<../quadratic-formula/>) yields the following.

\[x_{1,2} = \frac{2 \pm \sqrt{(-2)^2 - 4 \cdot 3 \cdot 4}}{2 \cdot 3}\]

Computing the discriminant:

\[\Delta = 4 - 48 = -44\]

Since \(\Delta < 0\), the equation admits no real solutions. Writing \(\sqrt{-44} = 2\sqrt{11}\, i\):

\[x_{1,2} = \frac{2 \pm 2\sqrt{11}\, i}{6} = \frac{1 \pm \sqrt{11}\, i}{3}\]

The solution is:

\[x_1 = \frac{1 + \sqrt{11}\, i}{3} \qquad x_2 = \frac{1 - \sqrt{11}\, i}{3}\]

## Theorem (complex roots of real quadratics are conjugates)

When $\Delta<0$ the roots are $\tfrac{-b}{2a}\pm i\tfrac{\sqrt{|\Delta|}}{2a}$, a conjugate pair, and the quadratic factors as $a\left(x-r\right)\left(x-\bar r\right)$ with $r\bar r=c/a$.

## Proof

The formula gives $\sqrt{\Delta}=i\sqrt{|\Delta|}$ for negative $\Delta$, so the two roots differ only in the sign of the imaginary part. The product $r\bar r=\left(\tfrac{-b}{2a}\right)^2+\left(\tfrac{\sqrt{|\Delta|}}{2a}\right)^2=\tfrac{b^2+|\Delta|}{4a^2}=\tfrac{4ac}{4a^2}=\tfrac ca$.

## Worked example

**Step 1.** $x^2+2x+5$: $\Delta=4-20=-16$.
**Step 2.** Roots $\tfrac{-2\pm4i}{2}=-1\pm2i$.
**Step 3.** The vertex is at $(-1,4)$ above the axis.

**Answer.** roots $-1+2i$ and $-1-2i$.

**Check.** Sum $-2=-b/a$ and product $5=c/a$, as Vieta requires even for complex roots.

### Common mistake

writing the conjugate pair as $-1\pm 4i$, forgetting to divide the imaginary part by $2a$.
