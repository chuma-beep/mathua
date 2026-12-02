> Content sourced from [Algebrica](https://algebrica.org/differential-of-a-function/), CC BY-NC 4.0

# Differential of a Function

Consider \(f(x)\) a [differentiable](<../derivatives>) function on the interval \([a,b]\). Since the function is differentiable, it is also [continuous](<../continuous-functions/>) on the given interval. Let us consider two points \(x\) and \(x + \Delta x \in [a,b]\).

It is defined the differential of a function \(f(x)\), relative to the point \(x\) and the increment \(\Delta x\), as the product of the derivative of the function evaluated at \(x\) and the increment \(\Delta x\):

\[\mathrm{d}y = f'(x) \cdot \Delta x \tag{1} \]

The differential of the independent variable \(x\) is equal to the increment of the variable itself: \(\mathrm{d}x = \Delta x.\) By substituting the value into the definition, we obtain:

\[\mathrm{d}y = f'(x) \cdot \mathrm{d}x \tag{2} \]

From the formula, it follows that the first derivative of a function is the ratio between the differential of the function and that of the independent variable:

\[f'(x) = \frac{\mathrm{d}y}{\mathrm{d}x} \tag{3} \]

![](/diagrams/algebrica/differential.png)

From a geometric point of view, consider the triangle ABC. By the properties of [trigonometry](<../tag/trigonometry/>) and of right triangles, the side \(\overline{BC}\) can be rewritten as:

\[\overline{BC} = \overline{AB} \cdot \tan(\alpha) \tag{4}\]

where \(\overline{AB} = \Delta x\) and \(\tan(\alpha) = f'(x)\). The equality \((4)\) can therefore be rewritten as:

\[\begin{align} \overline{BC} &= \overline{AB} \cdot \tan(\alpha) \tag{5} \\\\[0.5em] &= \Delta x \cdot f'(x) \\\\[0.5em] &= \mathrm{d}y \end{align} \]

In other words, the differential \( dy \) is the change in the ordinate of the tangent line to the curve when moving from point A with abscissa \( x \) to point B with abscissa \( x + \Delta x \).

## Theorem (differentiability implies continuity and linear approximation)

If \(f\) is differentiable at \(a\) with derivative \(f'(a)\), then \(f\)
is continuous at \(a\), and
\[
f(a+h)=f(a)+f'(a)h+o(h)\qquad (h\to 0).
\]

## Proof

By definition of the derivative,
\[
\frac{f(a+h)-f(a)}{h}\longrightarrow f'(a).
\]
Hence \(f(a+h)-f(a)=h\left(f'(a)+r(h)\right)\) with \(r(h)\to 0\). Letting
\(h\to 0\) gives \(f(a+h)-f(a)\to 0\), so \(f\) is continuous at \(a\). The
same identity rearranges to
\(f(a+h)=f(a)+f'(a)h+h\,r(h)\), and \(h\,r(h)=o(h)\).

## Worked example

Use the linear approximation of \(f(x)=x^{2}\) at \(a=3\) to estimate
\(f(3.02)\).

Here \(f'(x)=2x\), so \(f'(3)=6\) and
\[
f(3.02)\approx f(3)+f'(3)(0.02)=9+6(0.02)=9.12.
\]

**Answer.** \(9.12\).

**Check.** The exact value is \(3.02^{2}=9.1204\), so the error is \(0.0004\). That
agrees with the second-order term \(\tfrac12 f''(3)h^{2}=h^{2}=0.0004\).

### Common mistake

The differential \(dy=f'(x)\,dx\) is the linear part of the change, not
the exact change. For \(x^{2}\) at \(3\) with \(dx=0.02\) it returns \(0.12\),
while the true change is \(0.1204\). The gap is second order in \(dx\), so it
shrinks faster than \(dx\) but does not vanish.
