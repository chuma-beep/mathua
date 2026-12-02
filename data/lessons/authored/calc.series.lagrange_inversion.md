# Lagrange inversion

Lagrange inversion extracts the coefficients of an inverse function without solving for the function explicitly. It is the standard tool for counting problems stated by an implicit equation.

## The inversion formula

Suppose \(w=z\phi(w)\) and \(\phi(0)\ne0\). The coefficient of \(z^n\) in the solution \(w(z)\) is
\[
[z^n]w(z)=\frac1n[t^{n-1}]\phi(t)^n.
\]
Only one coefficient of one power of \(\phi\) is needed. For small \(n\) the binomial theorem finishes the calculation.

The formula is valid for \(n\ge1\). The constant term is zero because \(w(0)=0\). Each application therefore starts by expanding \(\phi(t)^n\) and reading the term one degree below \(n\).

## The exponential case

Take \(w=z e^w\), so \(\phi(t)=e^t\). Then \(\phi(t)^n=e^{nt}\), and the coefficient of \(t^{n-1}\) is \(n^{n-1}/(n-1)!\). Dividing by \(n\) gives
\[
[z^n]w=\frac{n^{n-1}}{n!}.
\]
These are the coefficients of the tree function. For \(n=1\) the coefficient is 1 and for \(n=2\) it is 1. For \(n=3\) it is \(3/2\).

## Catalan coefficients

Take \(w=z/(1-w)\), which is equivalent to \(w=z(1+w+\cdots)\). The solution is the generating function of the Catalan numbers. The inversion formula with \(\phi(t)=1/(1-t)\) gives
\[
[z^n]w=\frac{1}{n+1}\binom{2n}{n}.
\]
The first values are 1, 1, 2, 5, 14 and 42. They count binary trees, balanced parentheses and many other structures. The coefficient is always an integer even though the formula contains a division.

## Worked example

The tree function \(w=ze^w\) has \(\phi(w)=e^w\). The inversion formula gives, for \(n\ge 1\),
\[
[z^n]w(z)=\frac1n[t^{n-1}]e^{nt}=\frac1n\cdot\frac{n^{n-1}}{(n-1)!}=\frac{n^{n-1}}{n!}.
\]
Thus \(w=z+z^2+\frac32z^3+\frac83z^4+\cdots\). Check the \(z^3\) term. With \(w=z+z^2+\frac32z^3\), the coefficient of \(z^2\) in \(e^w=1+w+w^2/2+w^3/6\) is \(1+\frac12=\frac32\), so multiplying by \(z\) gives \(\frac32z^3\). Check the \(z^4\) term the same way: the coefficient of \(z^3\) in \(e^w\) is \(\frac32+1+\frac16=\frac83\), and multiplying by \(z\) gives \(\frac83z^4\).

## Derivation

Use the residue formula for the coefficient,
\[
[z^n]w(z)=\frac1{2\pi i}\oint\frac{w(z)}{z^{n+1}}\,dz.
\]
On the inverse branch \(z=w/\phi(w)\), so
\[
dz=\frac{\phi(w)-w\phi'(w)}{\phi(w)^2}\,dw,
\]
and the integrand becomes
\[
\frac{w}{w^{n+1}}\phi(w)^{n+1}\cdot\frac{\phi(w)-w\phi'(w)}{\phi(w)^2}\,dw
=\frac{\phi(w)^n}{w^n}\left(1-\frac{w\phi'(w)}{\phi(w)}\right)dw.
\]
The residue at \(w=0\) is the coefficient of \(w^{-1}\). The first part contributes \([w^{n-1}]\phi(w)^n\). The second contributes
\[
[w^{n-1}]\frac{w\phi'(w)\phi(w)^{n-1}}{w^n}=[w^{n-2}]\phi'(w)\phi(w)^{n-1}
=\frac1n[w^{n-2}](\phi(w)^n)'=\frac{n-1}{n}[w^{n-1}]\phi(w)^n.
\]
Subtracting, the residue is \((1-(n-1)/n)[w^{n-1}]\phi(w)^n=(1/n)[w^{n-1}]\phi(w)^n\), which is the stated formula. The contour is small enough to enclose only the origin and to stay on the branch where \(w(0)=0\).
