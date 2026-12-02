# Separable extensions

## Repeated Roots

A polynomial is separable when it has no repeated root in an algebraic closure.

Equivalently, it is coprime with its formal derivative.

A field extension is separable when every element has a separable minimal polynomial.

## Characteristic Zero and Characteristic p

Over a field of characteristic zero every irreducible polynomial is separable.

In characteristic p the derivative of x to the p minus a is zero.

That vanishing derivative produces a purely inseparable extension.

## Finite Fields

Every finite extension of a finite field is separable because the Frobenius map is bijective.

The derivative test remains the quickest computational check.

Typical questions ask for a derivative degree or for the number of distinct roots.

The derivative is the fastest separability test. If the derivative shares a nonconstant factor with the polynomial, a repeated root exists. In characteristic zero this cannot happen for an irreducible polynomial, so the interesting cases are all in positive characteristic.

## Theorem (Separability and the derivative criterion)

Let $f \in K[x]$ be irreducible. Then $f$ is separable if and only if $f' \ne 0$ and $\gcd(f, f') = 1$, which over a perfect field is automatic for irreducible $f$.

## Proof

If $f$ has a repeated root $\alpha$ in a splitting field, then $\alpha$ is a root of both $f$ and $f'$ because $f = (x - \alpha)^2 g$ gives $f' = 2(x-\alpha)g + (x-\alpha)^2g'$, vanishing at $\alpha$. So $\gcd(f,f') \ne 1$ and, since $f$ is irreducible, $f \mid f'$, forcing $f' = 0$ by degree. Conversely a common root of $f$ and $f'$ is a repeated root of $f$. Over a perfect field an irreducible $f$ has $f' \ne 0$ unless $f$ is constant in $x^p$, which is impossible because every coefficient is then a $p$-th power.

## Worked example

Check separability of $x^3 - 2$ over $\mathbb{Q}$.

**Step 1.** $f' = 3x^2$.

**Step 2.** $\gcd(x^3 - 2, 3x^2) = 1$, since $0$ is not a root of $f$.

**Step 3.** Hence $f$ is separable.

**Answer.** The polynomial has three distinct roots in its splitting field.

**Check.** The roots are $\sqrt[3]{2}$, $\sqrt[3]{2}\zeta_3$ and $\sqrt[3]{2}\zeta_3^2$, all distinct since $\zeta_3 \ne 1$.

### Counterexample

Irreducibility does not give separability in characteristic $p$, and the standard example is $x^p - t$ over $\mathbb{F}_p(t)$. Its derivative is $px^{p-1} = 0$, so $f$ and $f'$ share a factor trivially, and in a splitting field the polynomial has the single root $\sqrt[p]{t}$ repeated $p$ times. The ground field is imperfect, which is exactly what allows this.
