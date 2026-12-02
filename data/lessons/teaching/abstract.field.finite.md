# Finite Fields

A finite field is a field with finitely many elements. Its size is forced to be a prime power, its additive group is a vector space over its prime field, and its multiplicative group is cyclic. These three facts are proved here rather than quoted, because each one fails for a reason worth seeing: a composite characteristic creates zero divisors, the additive group need not be cyclic, and cyclicity of the units needs an argument about roots of polynomials.

## Worked: F_4 exists, order-6 fields do not

Start with $\mathbb{F}_2 = \{0,1\}$ and the polynomial $f(x) = x^2 + x + 1$. Evaluating at both elements gives $f(0) = 1$ and $f(1) = 1 + 1 + 1 = 1$, so $f$ has no root in $\mathbb{F}_2$. A quadratic with no root is irreducible, so the quotient
$$
\mathbb{F}_4 = \mathbb{F}_2[x]/(x^2+x+1)
$$
is a field. Writing $\omega$ for the class of $x$, the relation $\omega^2 + \omega + 1 = 0$ reads $\omega^2 = \omega + 1$, and the four elements are $0, 1, \omega, \omega+1$. Addition is componentwise mod 2, so $\omega + (\omega+1) = 1$; multiplication uses $\omega^2 = \omega+1$, for instance $\omega(\omega+1) = \omega^2+\omega = (\omega+1)+\omega = 1$. The quotient construction guarantees every nonzero class is invertible, so the axioms hold without checking them case by case.

The general order statement is a filter. If $F$ is a finite field, its characteristic is a prime $p$, because the characteristic generates a subring isomorphic to $\mathbb{Z}/m$ and a field cannot contain zero divisors. The additive group of $F$ is then a vector space over $\mathbb{F}_p$, so $|F| = p^n$ for the dimension $n$.

This is why no field has six elements. In $\mathbb{Z}/6$ the elements $2$ and $3$ are nonzero and $2 \cdot 3 = 0$, so $\mathbb{Z}/6$ is not even a domain; a field of characteristic $6$ would contain that failure. Six is not a prime power, and neither is any composite with more than one prime factor. A field of order $p^n$ exists for every prime $p$ and every $n \ge 1$, built as $\mathbb{F}_p[x]/(f)$ for an irreducible $f$ of degree $n$. Such an $f$ exists: $x^{p^n}-x$ is squarefree, its irreducible factors have degrees dividing $n$, and the factor containing a root of degree $n$ supplies the required polynomial. The filter is therefore exact.

## Worked: F_4^× has order 3

Removing zero leaves $\mathbb{F}_4^\times = \{1, \omega, \omega+1\}$, a group of order $3$ under multiplication. Compute the powers of $\omega$:
$$
\omega^2 = \omega+1, \qquad \omega^3 = \omega(\omega+1) = \omega^2+\omega = (\omega+1)+\omega = 1.
$$
So $\omega$ has order $3$ and generates the whole group, which is therefore cyclic.

For a general finite field the same conclusion holds: $\mathbb{F}_q^\times$ is cyclic of order $q-1$. The proof counts roots. If the exponent of the abelian group $\mathbb{F}_q^\times$ were $d < q-1$, every element would satisfy $x^d = 1$, but the polynomial $x^d - 1$ has at most $d$ roots in a field, while the group has $q-1$ elements. Hence some element has order $q-1$ and generates the group. Such an element is called primitive; in $\mathbb{F}_4$ it is $\omega$, and in $\mathbb{F}_8 = \mathbb{F}_2[x]/(x^3+x+1)$ the class of $x$ has order $7$.

## Frobenius

The map $\varphi(x) = x^p$ is a field homomorphism on a field of characteristic $p$, because
$$
(x+y)^p = x^p + y^p, \qquad (xy)^p = x^p y^p,
$$
the first identity from the binomial theorem with all intermediate binomial coefficients divisible by $p$. It is injective since a field homomorphism has trivial kernel, and a finite field makes it surjective, so $\varphi$ is an automorphism. It fixes exactly $\mathbb{F}_p$, the roots of $x^p - x$.

On $\mathbb{F}_{p^n}$ the iterate $\varphi^n$ is the identity because every element satisfies $x^{p^n} = x$. For $\mathbb{F}_4$ the Frobenius sends $\omega$ to $\omega^2 = \omega+1$ and $\omega+1$ back to $\omega$, so it exchanges the two primitive elements and has order $2$. In general $\varphi$ generates the Galois group $\operatorname{Gal}(\mathbb{F}_{p^n}/\mathbb{F}_p)$, a cyclic group of order $n$, which is why finite fields are the cleanest example of a cyclic Galois extension.

## Theorem (Order of a finite field)

A finite field has $p^n$ elements for some prime $p$ and $n \ge 1$, its prime subfield is $\mathbb{F}_p$, it is a vector space of dimension $n$ over that subfield, and its multiplicative group is cyclic of order $p^n - 1$.

## Proof

The characteristic is a prime $p$ by the classification of prime subfields, and the prime subfield is $\mathbb{F}_p$. Since $K$ is finite it is a finite-dimensional vector space over $\mathbb{F}_p$, of some dimension $n$, so $|K| = p^n$. The multiplicative group is finite and abelian; a finite subgroup of the multiplicative group of a field is cyclic because the equation $x^d = 1$ has at most $d$ roots, which rules out the structure that would produce a noncyclic group.

## Worked example

Construct $\mathbb{F}_4$ and check the order count.

**Step 1.** Take $\mathbb{F}_2[x]/(x^2 + x + 1)$, which is a field because $x^2 + x + 1$ has no root in $\mathbb{F}_2$.

**Step 2.** The elements are $0, 1, x, x+1$, so $4 = 2^2$.

**Step 3.** The multiplicative group has order $3$, generated by $x$: $x^2 = x + 1$, $x^3 = 1$.

**Answer.** $\mathbb{F}_4$ has four elements and cyclic unit group of order $3$.

**Check.** There is no field with six elements, since $6$ is not a prime power, matching the necessary condition.

### Counterexample

The condition is necessary but not sufficient for the order alone to determine the field up to isomorphism only when the order is a prime power, which it always is; the honest failure is that not every prime power arises from a given irreducible polynomial. Over $\mathbb{F}_2$ the polynomial $x^4 + x^3 + x^2 + x + 1$ is irreducible and gives $\mathbb{F}_{16}$, while $x^4 + x$ is not, since $0$ and $1$ are roots. The field exists for every $p^n$, but the choice of polynomial matters for the construction, not for the isomorphism type.
