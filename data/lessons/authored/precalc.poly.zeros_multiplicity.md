# The multiplicity of a zero

## What multiplicity means

When a factor \(x - a\) appears \(k\) times in a polynomial, the zero at \(a\) has multiplicity \(k\). Factoring completely shows the multiplicities directly: \(p(x) = (x-2)^3(x+1)\) has a zero of multiplicity 3 at 2 and of multiplicity 1 at -1.

The total of the multiplicities is the degree, which is the fundamental theorem of algebra counted rather than stated.

## Even and odd multiplicities

An even multiplicity makes the graph touch the axis and turn back, because the factor is positive on both sides of \(a\). An odd multiplicity makes it cross, and a multiplicity of 1 crosses at an angle while a higher odd one crosses flat.

That is the whole reason the multiplicity is worth finding: the exponent tells you the shape of the graph at the zero without plotting anything.

## Finding the multiplicity

From a factored form it is the exponent. From an unfactored polynomial the multiplicity is found by differentiating: if \(p(a) = p'(a) = \cdots = p^{(k-1)}(a) = 0\) and the \(k\)th derivative is not zero, the multiplicity is \(k\).

For \((x-2)^3(x+1)\), the first two derivatives vanish at 2 and the third does not, which agrees with the exponent.

## Theorem (multiplicity and local shape)

Suppose $p(x) = (x-c)^m q(x)$ with $q(c) \neq 0$ and $m \ge 1$. Then near $c$ the graph of $p$ crosses the axis when $m$ is odd and touches it without crossing when $m$ is even.

## Proof

Write $p(x) = (x-c)^m q(x)$ with $q$ continuous and $q(c)\neq 0$. For $x$ close to $c$, $q(x)$ keeps the sign of $q(c)$, so the sign of $p$ is the sign of $q(c)$ times the sign of $(x-c)^m$. The factor $(x-c)^m$ changes sign exactly when $m$ is odd, because an even power is non-negative. Hence the sign of $p$ flips at $c$ for odd $m$ and does not for even $m$.

## Worked example

**Step 1.** Take $f(x) = (x-1)^2(x+2)^3$.

**Step 2.** At $x=1$ the multiplicity is $2$, which is even, so the graph touches the axis and turns back. On both sides the factor $(x-1)^2 > 0$ and $(x+2)^3 > 0$, so $f > 0$ near $1$.

**Step 3.** At $x=-2$ the multiplicity is $3$, which is odd, so the graph crosses. For $x$ slightly greater than $-2$, $(x+2)^3 > 0$ and $f > 0$; slightly less, $(x+2)^3 < 0$ and $f < 0$.

**Step 4.** The degree is $5$, so the ends behave like $x^5$: down on the left, up on the right.

**Answer.** $f$ touches at $x=1$, crosses at $x=-2$, and has end behaviour of an odd-degree polynomial.

**Check.** $f(0) = 8$ and $f(2) = 64$ are both positive, while $f(-3) = 4 \cdot (-1) = -4$ is negative, matching the predicted signs.

### Common mistake

Assuming every zero is a crossing, or reading the multiplicity from the degree of the whole polynomial rather than the exponent on that particular factor.
