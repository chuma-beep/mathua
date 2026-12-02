# Polynomial Rings and Field Extensions

**Polynomial ring:** For a ring $R$, $R[x]$ is the set of polynomials with coefficients in $R$, added and multiplied in the usual way. When $R$ is a field, $R[x]$ behaves like the integers: it is a PID, so every ideal is principal and each quotient is controlled by a single polynomial.

## Ideals by evaluation

The map "evaluate at 0" sends $R[x]$ onto $R$; its kernel is $(x)$, the polynomials with zero constant term. So $R[x]/(x)\cong R$: quotienting by $(x)$ just sets $x=0$ everywhere.

## Worked: R[x]/(x^2+1) is C

Take two cosets and multiply them:
1. $(a+bx)+(x^2+1)$ times $(c+dx)+(x^2+1)$ gives $ac+(ad+bc)x+bd\,x^2$.
2. Reduce with $x^2=-1$: $(ac-bd)+(ad+bc)x$.
3. Compare with $(a+bi)(c+di)=(ac-bd)+(ad+bc)i$, identical bookkeeping. The class of $x$ behaves exactly as $i$.

So $x^2+1$, irreducible over $\mathbb R$, generates a maximal ideal, and the quotient is a field: $\mathbb R[x]/(x^2+1)\cong\mathbb C$.

## Worked: adjoining a square root

In $\mathbb Q[x]/(x^2-2)$, the class of $x$ squares to 2, so it behaves as $\sqrt2$: the quotient is $\mathbb Q(\sqrt2)$. Every element is $a+bx$ with $a,b\in\mathbb Q$, a 2-dimensional $\mathbb Q$-vector space. In general, irreducible $p(x)$ of degree $n$ gives an $n$-dimensional extension.

## When the quotient is not a field

$x^2$ is not irreducible, so $(x^2)$ is not maximal: in $\mathbb R[x]/(x^2)$ the class of $x$ is nonzero but squares to zero, a zero divisor. Reducible modulus gives zero divisors, so the quotient is not a field.

## Theorem (Degree and the polynomial ring)

Let $R$ be an integral domain. In $R[x]$ the degree is additive, $\deg(fg) = \deg f + \deg g$, the ring is a domain, and its units are the units of $R$. Division with remainder works for any nonzero divisor whose leading coefficient is a unit.

## Proof

The leading term of $fg$ is the product of the leading terms, whose coefficient is nonzero because $R$ is a domain and whose degree is the sum of the degrees. So the product is nonzero and the degree formula holds. A product is zero only if one factor is, so $R[x]$ is a domain. Units have degree $0$ and are units of $R$. For division, induct on the degree of $f$: subtract $a_n b_m^{-1}x^{n-m}g$ if the leading coefficient $b_m$ is a unit, reducing the degree.

## Worked example

Divide $x^3 + 2x^2 + 1$ by $x + 1$ over $\mathbb{Z}$.

**Step 1.** Subtract $x^2(x+1)$: remainder $x^2 + 1$.

**Step 2.** Subtract $x(x+1)$: remainder $-x + 1$.

**Step 3.** Subtract $-(x+1)$: remainder $2$.

**Answer.** $x^3 + 2x^2 + 1 = (x^2 + x - 1)(x+1) + 2$.

**Check.** Expanding gives $x^3 + x^2 + x^2 + x - x - 1 = x^3 + 2x^2 - 1$, plus $2$ equals the dividend, confirming the remainder.

### Counterexample

Degree is not additive over a ring with zero divisors. In $\mathbb{Z}_6[x]$ take $f = 2x + 1$ and $g = 3x + 1$, both of degree $1$. Then $fg = 6x^2 + 5x + 1 = 5x + 1$, of degree $1$, not $2$. The leading coefficients multiply to zero, and the domain hypothesis is exactly what prevents this collapse.
