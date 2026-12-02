# Taylor Remainder and Error Bounds

A Taylor polynomial approximates a function near a point. The remainder measures what the polynomial leaves out, and an error bound says how large that remainder can be.

## The remainder term

Write \(f(x)=P_n(x)+R_n(x)\), where \(P_n\) is the Taylor polynomial of degree \(n\) at \(a\). The remainder \(R_n(x)\) is the exact difference between the function and the polynomial. It is not the same as the next term of the series, although the next term often gives a useful estimate.

For \(f(x)=e^x\) at \(a=0\), the degree-two polynomial is \(1+x+x^2/2\). At \(x=1\) it gives 2.5 while \(e\) is about 2.718, so the remainder is about 0.218.

## Bounding the remainder

The Lagrange form says that for some point \(c\) between \(a\) and \(x\), \(R_n(x)=f^{(n+1)}(c)(x-a)^{n+1}/(n+1)!\). If \(|f^{(n+1)}|\le M\) on the interval, then \(|R_n(x)|\le M|x-a|^{n+1}/(n+1)!\).

For \(e^x\) on \([0,1]\), the derivative is always \(e^x\), so \(M=e\). The degree-four bound at \(x=1\) is \(e/5!\), about 0.0227. A larger interval or a lower degree gives a weaker bound.

## Choosing enough terms

To guarantee an error below a tolerance, choose \(n\) so the bound is smaller than the tolerance. For \(e^x\) on \([0,1]\), the bound is \(e/(n+1)!\). At \(n=5\) it is about 0.0038, and at \(n=6\) it is about 0.00054.

For an alternating series that satisfies the Leibniz conditions, the remainder is bounded by the first omitted term. That test is often sharper than a general Taylor bound, but it applies only when the series alternates and its terms decrease to zero.

## Worked example

Approximate \(e^x\) by its degree-five Maclaurin polynomial on \([0,1]\):
\[
P_5(x)=1+x+\frac{x^2}{2}+\frac{x^3}{6}+\frac{x^4}{24}+\frac{x^5}{120}.
\]
At \(x=1\), \(P_5(1)=2.716667\) while \(e=2.718282\), so the error is \(0.001615\). The Lagrange bound is
\[
|R_5(1)|\le\frac{e^1}{(5+1)!}=\frac{2.718282}{720}=0.003775,
\]
which is correct but not tight. On \([0,1]\) the sixth derivative is \(e^\xi\le e\), and the bound follows. For the alternating series \(\ln(1+x)=\sum(-1)^{n+1}x^n/n\) at \(x=1\), the next-term bound gives a much sharper estimate than the Lagrange formula, because the series alternates.

## Derivation

Integrate the derivative \(n+1\) times to write the remainder as an integral:
\[
f(x)=\sum_{k=0}^{n}\frac{f^{(k)}(0)}{k!}x^k+\frac1{n!}\int_0^x f^{(n+1)}(t)(x-t)^n\,dt.
\]
This follows by induction on \(n\): the case \(n=0\) is the fundamental theorem of calculus, and integrating by parts in the remainder increases \(n\) by one. Bound the integral by replacing \(|f^{(n+1)}(t)|\) with its maximum \(M\) on the interval between \(0\) and \(x\):
\[
|R_n(x)|\le\frac{M}{n!}\int_0^x(x-t)^n\,dt=\frac{M}{(n+1)!}x^{n+1}.
\]
This is the Lagrange remainder bound. If the derivatives are bounded by \(M\) for all \(n\) on the interval, the bound tends to zero and the Taylor series converges to the function there. The bound is an upper estimate, not the actual error; for alternating series the next-term bound is usually smaller. The remainder formula also shows why the next term of the series is not the error in general: the error depends on the size of the derivative between the centre and the point, not on the derivative at the centre alone.
