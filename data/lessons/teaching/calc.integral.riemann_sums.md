# Riemann Sums

A Riemann sum turns a continuous function into a finite sum of rectangles. It is the bridge between adding values and integrating a function.

## Partitioning an interval

A partition of \([a,b]\) divides the interval into subintervals. If the subintervals have equal width and there are \(n\) of them, the width is \(\Delta x=(b-a)/n\). Choose one sample point in each subinterval, such as the left endpoint, the right endpoint or the midpoint.

The choice of sample point matters for a finite sum. For \(f(x)=x^2\) on \([0,3]\) with three subintervals, the right endpoints are 1, 2 and 3. The right Riemann sum is \(1^2+2^2+3^2=14\), because each rectangle has width one.

## Building a Riemann sum

For a partition with widths \(\Delta x_i\) and sample points \(x_i^*\), the Riemann sum is \(\sum f(x_i^*)\Delta x_i\). A right-endpoint sum uses the right end of each subinterval. A left-endpoint sum uses the left end.

On \([0,4]\) with four unit subintervals, the left endpoints for \(f(x)=x\) are 0, 1, 2 and 3, so the left sum is 6. The right endpoints are 1, 2, 3 and 4, so the right sum is 10. The two sums differ because the function is increasing.

## The definite integral as a limit

As the number of subintervals grows and the largest width shrinks to zero, the Riemann sums approach the definite integral. For an integrable function, \(\lim_{n\to\infty}\sum f(x_i^*)\Delta x=\int_a^b f(x)\,dx\).

The limit is independent of the sample points for a continuous function. For \(f(x)=x\) on \([0,4]\), both the left and right sums approach the area 8. This limiting value is the definite integral, and it can be positive, negative or zero.

## Theorem (Riemann sums)

Let \(f\) be continuous on \([a,b]\), let \(a=x_0<x_1<\dots<x_n=b\) be a partition with mesh \(\Delta x_i=x_i-x_{i-1}\), and pick a sample point \(x_i^*\in[x_{i-1},x_i]\). The Riemann sum is
\[
S=\sum_{i=1}^n f(x_i^*)\,\Delta x_i.
\]
As the mesh tends to zero, \(S\) tends to a limit independent of the partitions and the sample points, and that limit is \(\int_a^b f\).

## Proof

Continuity on the closed interval makes \(f\) uniformly continuous. Hence the oscillation of \(f\) on any subinterval of small mesh is uniformly small, so the upper and lower sums differ by at most \(\omega(\delta)(b-a)\), which tends to zero with \(\delta\). Every Riemann sum is trapped between those two sums, so all of them converge to the same number.

## Worked example

Compute \(\int_0^2 x^2\,dx\) from right endpoints. With \(n\) equal parts, \(x_i=2i/n\) and \(\Delta x=2/n\), so
\[
S_n=\sum_{i=1}^n \left(\frac{2i}{n}\right)^2\frac{2}{n}
=\frac{8}{n^3}\sum_{i=1}^n i^2
=\frac{8}{n^3}\cdot\frac{n(n+1)(2n+1)}{6}.
\]
The expression simplifies to \(\frac{8}{3}\left(1+\frac1n\right)\left(1+\frac1{2n}\right)\), which tends to \(8/3\).

**Answer.** \(8/3\).

**Check.** The antiderivative \(x^3/3\) gives \(8/3\) at \(x=2\). For \(n=10\), \(\sum i^2=385\), so \(S_{10}=8\cdot385/1000=3.08\), and the factorised form gives \((8/3)(1.1)(1.05)=3.08\).

### Common mistake

A Riemann sum is not equal to the integral for a finite partition; it only converges as the mesh shrinks. The choice of sample points changes each finite sum but not the limit for a continuous function, so an answer that depends on the tags signals an error in the limit.
