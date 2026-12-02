# The error in linear approximation

A linear approximation leaves an error controlled by the second derivative. The bound is half the curvature times the square of the distance from the base point.

## The bound

If \(|f''|\le M\) and the step is \(d\), the error is at most \(Md^{2}/2\). The square is why a linear approximation is good near the base point and poor far from it.

## The curvature

Doubling the second-derivative bound doubles the error bound. The curvature enters linearly while the step enters quadratically.

## Scaling the step

Multiplying the step by \(k\) multiplies the error bound by \(k^{2}\). A step twice as large can be four times as wrong, which is the practical warning behind the formula.

To check your understanding, read the curvature bound, double the bound and scale the step.

The linear error is bounded by half the curvature times the squared step.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Linear error propagation)

Let \(f\) be twice differentiable near \(a\) with \(|f''|\le M\) on the interval between \(a\) and \(a+h\). Then
\[
f(a+h)=f(a)+f'(a)h+R,\qquad |R|\le \frac{M}{2}h^2 .
\]
Hence a measurement error \(h\) in the input produces the output error \(f'(a)h\) to first order, and the relative error satisfies
\[
\frac{|\Delta f|}{|f(a)|}\approx \left|\frac{a f'(a)}{f(a)}\right|\frac{|h|}{|a|}.
\]

## Proof

Taylor's theorem with the Lagrange remainder gives
\[
f(a+h)=f(a)+f'(a)h+\frac{f''(c)}{2}h^2
\]
for some \(c\) between \(a\) and \(a+h\). Bounding \(|f''(c)|\) by \(M\) gives the stated remainder bound. Dividing the linear term by \(f(a)\) and multiplying by \(a/a\) gives the relative-error formula.

## Worked example

The volume of a sphere is \(V(r)=\frac{4}{3}\pi r^3\). A radius of \(5\) cm is measured with an error of at most \(0.02\) cm. Here \(V'(r)=4\pi r^2\), so
\[
\Delta V\approx V'(5)(0.02)=4\pi(25)(0.02)=2\pi\approx 6.283\ \text{cm}^3 .
\]
The relative error is about \(3(0.02/5)=0.012\), that is \(1.2\) percent.

**Answer.** The volume error is about \(6.283\ \text{cm}^3\), or \(1.2\) percent of \(V(5)=523.6\ \text{cm}^3\).

**Check.** The exact volume at \(r=5.02\) is \(529.9\ \text{cm}^3\), a change of \(6.3\ \text{cm}^3\), within \(0.05\) of the linear estimate. The second-order term is \(\frac{1}{2}V''(5)(0.02)^2=\frac{1}{2}(8\pi(5))(0.0004)\approx 0.025\).

### Common mistake

The error in \(r^3\) is not three times the error in \(r\); the relative errors scale by the exponent, so \(\Delta V/V\approx 3\,\Delta r/r\). Another error is to add the absolute errors of radius and volume, which mixes units.
