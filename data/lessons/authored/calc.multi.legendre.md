# Legendre polynomials and their generating function

Legendre polynomials are the orthogonal polynomials on the interval from -1 to 1 with unit weight.

## The generating function

The generating function is \((1-2xt+t^{2})^{-1/2}\), whose expansion in powers of \(t\) has the polynomials as coefficients.

The coefficient of \(t^{n}\) is the polynomial of degree \(n\). The first three are 1, \(x\) and \((3x^{2}-1)/2\).

For small \(t\) the square root expands as a power series. Each coefficient is a polynomial in \(x\). At \(x=0.5\) the third is \((0.75-1)/2\), which is -0.125.

## The recurrence relation

The recurrence is \((n+1)P_{n+1}=(2n+1)xP_{n}-nP_{n-1}\).

It needs only the two previous values at each step, which is how the polynomials are computed in practice. At \(n=1\) it gives \(2P_{2}=3x^{2}-1\).

At \(x=2\) the right side is 11, so \(P_{2}=5.5\). The recurrence is stable, unlike a direct expansion at large degree.

## Orthogonality

The relation is \(\int_{-1}^{1}P_{m}P_{n}\,dx=\frac{2}{2n+1}\) when the indices agree. It is zero otherwise.

For \(P_{1}\) and \(P_{2}\) the integral vanishes by symmetry, since one factor is odd. For \(P_{2}\) alone it is \(2/5\).

Integrating \((9x^{4}-6x^{2}+1)/4\) gives \((1/4)(18/5-4+2)\), which is 0.4.

The factor \(2/(2n+1)\) makes the polynomials a basis for the weighted space. Orthogonality is what makes a series of them usable for approximation.

## Theorem (Legendre's equation and orthogonality)

The Legendre polynomials $P_n$ satisfy $(1-x^2)y''-2xy'+n(n+1)y=0$ on $(-1,1)$, and
$\int_{-1}^{1}P_m(x)P_n(x)\,dx=\frac{2}{2n+1}\delta_{mn}$.

## Proof

Write the equation in self-adjoint form $\frac{d}{dx}\big((1-x^2)y'\big)+n(n+1)y=0$. For two
solutions $P_m,P_n$ multiply the $m$ equation by $P_n$, the $n$ equation by $P_m$, subtract and
integrate: the derivative terms collapse to a boundary term
$\big[(1-x^2)(P_m'P_n-P_mP_n')\big]_{-1}^{1}$, which vanishes because $1-x^2\to0$ at both ends.
What remains is $(n(n+1)-m(m+1))\int P_mP_n=0$, and for $m\ne n$ the bracket is nonzero. The
normalisation $\int P_n^2=\frac{2}{2n+1}$ follows from Rodrigues' formula by repeated integration
by parts.

## Worked example

Take $P_1=x$ and $P_2=\frac{3x^2-1}{2}$.

**Step 1.** Check $P_2$ solves the equation with $n=2$: $y'=3x$, $y''=3$, so
$(1-x^2)(3)-2x(3x)+2\cdot3\cdot\frac{3x^2-1}{2}=3-3x^2-6x^2+9x^2-3=0$.

**Step 2.** Integrate the product:
$\int_{-1}^{1}x\cdot\frac{3x^2-1}{2}\,dx=\frac12\int_{-1}^{1}(3x^3-x)\,dx$.

**Step 3.** Both $3x^3$ and $x$ are odd, so each integral over the symmetric interval is zero.

**Answer.** $\int_{-1}^{1}P_1P_2\,dx=0$, as orthogonality requires.

**Check.** The norm of $P_2$ is $\frac{2}{5}$: $\int_{-1}^{1}\frac{(3x^2-1)^2}{4}dx =\frac14\int_{-1}^{1}(9x^4-6x^2+1)dx=\frac14\big(\frac{18}{5}-4+2\big)=\frac{2}{5}$. Yes.

### Common mistake

Orthogonality is with respect to the unweighted integral on $(-1,1)$ only. Using
$\int_0^1 P_mP_n$ or dropping the factor $\frac{2}{2n+1}$ breaks the identity.
