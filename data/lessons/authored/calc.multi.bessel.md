# Bessel functions of the first kind

Bessel functions solve the radial part of the Laplacian in polar coordinates.

## The Bessel equation

The equation is \(x^{2}y''+xy'+(x^{2}-n^{2})y=0\) for a nonnegative integer order \(n\).

The equation is linear of second order. The coefficient of \(y'\) is singular at the origin. No elementary function solves the equation. Only one member of the two-parameter family stays finite there. For order 0 the equation becomes \(xy''+y'+xy=0\).

At \(x=1\) that equation reads \(y''+y'+y=0\), whose solutions oscillate with period \(4\pi/\sqrt{3}\), about 7.26.

## The series solution

The solution finite at the origin is \(J_{n}(x)=\sum_{k}(-1)^{k}\frac{1}{k!(k+n)!}(x/2)^{2k+n}\).

The factorials in the denominator make the series converge everywhere. Matching powers of \(x\) gives a two-term recurrence for the coefficients, which is where those factorials come from.

For order 0 the coefficient of \(x^{2}\) is \(-1/4\) and of \(x^{4}\) is \(1/64\).

## A worked value

At \(x=2\) the ratio \(x/2\) is 1, so \(J_{0}(2)\) is the alternating sum \(1-1+1/4-1/36+1/576\) and so on.

The partial sums are 0, 0.25, 0.2222 and 0.22396, settling near 0.2239. A few terms already give four correct digits. The first positive zero is at 2.4048.

The series gives values near the origin. The zeros give the frequencies of a drum.

## Theorem (Bessel functions and their orthogonality)

For $n\ge0$ the equation $x^2y''+xy'+(x^2-n^2)y=0$ has the solution
$J_n(x)=\sum_{k\ge0}\frac{(-1)^k}{k!\,\Gamma(k+n+1)}\big(\frac{x}{2}\big)^{2k+n}$, which converges
for every $x>0$; different zeros of $J_n$ give orthogonal functions with weight $x$.

## Proof

Substitute $y=\sum a_kx^{k+\rho}$; the indicial equation gives $\rho=\pm n$. For $\rho=n$ the
recurrence is $a_k=-\frac{a_{k-2}}{k(k+2n)}$, which produces the displayed series. The ratio of
successive terms tends to zero, so the series converges everywhere. For orthogonality put the
equation in Sturm–Liouville form $(xy')'+ \big(x-\frac{n^2}{x}\big)y=0$ and repeat the
self-adjoint subtraction used for Legendre, leaving the boundary term $x(J_n(\alpha x)J_n'(\beta x)-\dots)$ and hence weight $x$.

## Worked example

Compute $J_0$ to three terms and evaluate at $x=1$.

**Step 1.** $J_0(x)=\sum_k\frac{(-1)^k}{(k!)^2}\big(\frac{x}{2}\big)^{2k} =1-\frac{x^2}{4}+\frac{x^4}{64}-\cdots$.

**Step 2.** At $x=1$: $1-0.25+0.015625=0.765625$.

**Step 3.** The next term is $-\frac{1}{2304}\approx-0.000434$, so
$J_0(1)\approx0.76519$.

**Answer.** $J_0(1)\approx0.7652$, matching the tabulated value.

**Check.** $J_0(0)=1$ because only the $k=0$ term survives, and $J_0'(0)=0$ because the series
has only even powers. Both hold.

### Common mistake

Assuming $J_n$ vanishes at multiples of $\pi$ like sines. The zeros $2.405,5.520,8.654,\dots$ are
not equally spaced, and $J_0(0)=1$ while $\sin0=0$.
