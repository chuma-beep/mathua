# Gauss-Legendre quadrature

Gauss-Legendre quadrature chooses nodes and weights to integrate polynomials exactly. An \(n\)-point rule is exact for every polynomial of degree at most \(2n-1\).

## The two-point rule

On the interval \([-1,1]\) the two-point rule is
\[
\int_{-1}^{1}f(x)\,dx\approx f\left(-\frac{1}{\sqrt3}\right)+f\left(\frac{1}{\sqrt3}\right).
\]
The nodes are symmetric and the weights are both 1. The rule is exact for polynomials up to degree 3.

To use another interval, scale the nodes by the half-length and multiply the whole rule by the half-length. On \([-a,a]\) the nodes become \(\pm a/\sqrt3\) and each weight becomes \(a\).

For \(f(x)=x^2\) on \([-a,a]\), each node contributes \(a^3/3\), so the rule returns \(2a^3/3\), which is the exact integral.

## The three-point rule

The three-point rule adds the center node:
\[
\int_{-1}^{1}f(x)\,dx\approx\frac59 f\left(-\sqrt{\frac35}\right)+\frac89 f(0)+\frac59 f\left(\sqrt{\frac35}\right).
\]
The weights sum to 2, the length of the interval. The rule is exact for polynomials up to degree 5.

For \(f(x)=x^4\) on \([-a,a]\), the center term vanishes and each outer node contributes \(a^5/5\). The rule returns \(2a^5/5\). A four-point rule would be needed to integrate \(x^6\) exactly.

## Changing the interval

Every rule is stated on \([-1,1]\) and moved by an affine substitution. If the target interval is \([a,b]\), the midpoint is \((a+b)/2\) and the half-length is \((b-a)/2\).

The nodes are midpoint plus half-length times the standard nodes. Every weight is multiplied by the half-length. This scaling preserves the exactness degree.

For a linear function the two-point rule returns the exact integral, because the midpoint rule and the trapezoid rule agree on a line. For a quadratic it also returns the exact integral, which is the first nontrivial gain over the trapezoid rule.

## Worked example

Apply the two-point rule to $\int_0^2 x^3\,dx$, whose exact value is $4$.

The interval has midpoint $1$ and half-length $1$, so the nodes are $1\pm 1/\sqrt3$ and both weights are $1$. Hence

$$I\approx\left(1+\frac{1}{\sqrt3}\right)^3+\left(1-\frac{1}{\sqrt3}\right)^3.$$

Expanding, the odd powers of $1/\sqrt3$ cancel and

$$I\approx 2+6\cdot\frac13=4.$$

The rule is exact here because $x^3$ has degree $3$, the highest degree a two-point rule integrates exactly.

## Derivation

Seek nodes $x_1,x_2$ and weights $w_1,w_2$ on $[-1,1]$ that integrate $1,x,x^2,x^3$ exactly:

$$w_1+w_2=2,\qquad w_1x_1+w_2x_2=0,\qquad w_1x_1^2+w_2x_2^2=\frac23,\qquad w_1x_1^3+w_2x_2^3=0.$$

Symmetry suggests $x_2=-x_1$ and $w_1=w_2=1$. The third equation then reads $2x_1^2=2/3$, so $x_1=1/\sqrt3$. The first and fourth equations hold automatically. For general $n$, the nodes are the roots of the Legendre polynomial $P_n$. First choose the $n$ weights so the rule is exact on $1,x,\dots,x^{n-1}$; the Vandermonde system for the weights has a unique solution because the nodes are distinct. Now take any $p$ of degree at most $2n-1$ and divide it by $P_n$:

$$p(x)=q(x)P_n(x)+r(x),\qquad \deg r\le n-1.$$

Because $\deg q\le n-2$, orthogonality gives $\int_{-1}^1 qP_n=0$, so $\int p=\int r$. At each node $P_n(x_i)=0$, hence $p(x_i)=r(x_i)$, and the rule is exact on $r$. Therefore it is exact on $p$.
