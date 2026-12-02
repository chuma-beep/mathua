# Fresnel integrals

The Fresnel integrals describe the amplitude of a diffracted wave. They are defined by oscillatory integrals whose limits at infinity are finite.

## The cosine integral

The Fresnel cosine integral is
\[
C(x)=\int_0^x\cos\left(\frac{\pi t^2}{2}\right)dt.
\]
The integrand oscillates faster as \(t\) grows. The oscillations cancel, so \(C(x)\) approaches \(1/2\) as \(x\to\infty\).

At small \(x\) the integrand is close to 1 and \(C(x)\) is close to \(x\). The first correction is negative and of order \(x^5\), which is why the graph bends below the line \(y=x\).

## The sine integral

The Fresnel sine integral is
\[
S(x)=\int_0^x\sin\left(\frac{\pi t^2}{2}\right)dt.
\]
It also approaches \(1/2\) at infinity. Near zero the integrand behaves like \(\pi t^2/2\), so \(S(x)\) grows like \(\pi x^3/6\).

The two integrals are the components of the Cornu spiral. A point on the spiral has coordinates \((C(x),S(x))\), and the spiral winds toward \((1/2,1/2)\).

## Maclaurin coefficients

Substituting the cosine series and integrating term by term gives
\[
C(x)=\sum_{n=0}^{\infty}\frac{(-1)^n(\pi/2)^{2n}x^{4n+1}}{(2n)!(4n+1)}.
\]
The coefficient of \(x^{4n+1}\) is the displayed fraction. For \(n=0\) it is 1, for \(n=1\) it is \(-\pi^2/40\), and the signs alternate.

The numerical values in this lesson are approximations obtained by summing the series through enough terms. The series converges for every \(x\), but the number of useful terms grows with \(x\).

## Worked example

Estimate $S(1)=\int_0^1\sin(\pi t^2/2)\,dt$ from its Maclaurin series. Term-by-term integration gives

$$S(x)=\frac{\pi x^3}{6}-\frac{\pi^3x^7}{336}+\frac{\pi^5x^{11}}{42240}-\cdots,$$

because the $n$-th term is $(-1)^n(\pi/2)^{2n+1}x^{4n+3}/((2n+1)!(4n+3))$. At $x=1$,

$$S(1)=0.523599-0.092281+0.007245-0.000312=0.438251,$$

and the next term is smaller than $10^{-5}$. The numerical value is $0.438259$, so truncating after four terms already gives five correct digits. The same computation for $C(1)$ gives $0.779893$.

## Derivation

The power series for $\sin u$ converges uniformly on every bounded interval, so it may be integrated term by term:

$$\sin\left(\frac{\pi t^2}{2}\right)=\sum_{n=0}^\infty\frac{(-1)^n}{(2n+1)!}\left(\frac{\pi t^2}{2}\right)^{2n+1}.$$

Integrating $t^{4n+2}$ over $[0,x]$ produces the factor $x^{4n+3}/(4n+3)$, which is the formula used above. The limit at infinity is a separate question, since the series does not converge uniformly on $[0,\infty)$. Substitute $u=\pi t^2/2$, so $dt=du/\sqrt{2\pi u}$, to obtain

$$\int_0^\infty\sin\left(\frac{\pi t^2}{2}\right)dt=\frac{1}{\sqrt{2\pi}}\int_0^\infty\frac{\sin u}{\sqrt u}\,du.$$

The last integral converges by Dirichlet's test with $f(u)=\sin u$ and $g(u)=u^{-1/2}$, and its value is $\sqrt{\pi/2}$, which gives $1/2$ after the factor.
