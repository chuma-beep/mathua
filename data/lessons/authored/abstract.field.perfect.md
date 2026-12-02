# Perfect fields

A field is perfect when every algebraic extension is separable. Finite fields and fields of characteristic zero are perfect.

## Definition

Every irreducible polynomial over a perfect field has distinct roots in a splitting field.

## Examples

Finite fields are perfect, and so is every field of characteristic zero. The field \(\mathbb{F}_p(t)\) is not perfect.

## Inseparable degree

A purely inseparable extension of degree \(p^e\) has \(e\) inseparable layers.

To check your understanding, take an irreducible, check a finite field and take the p-th root.

Perfect fields are exactly those with no inseparable extensions.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Perfect fields)

A field $K$ is perfect if every algebraic extension is separable, equivalently every irreducible polynomial is separable. Fields of characteristic $0$ are perfect, and a field of characteristic $p$ is perfect exactly when every element is a $p$-th power.

## Proof

Over characteristic $0$ every irreducible polynomial has distinct roots because its derivative is nonzero and shares no factor with it. In characteristic $p$, an irreducible $f$ is inseparable exactly when $f(x) = g(x^p)$, that is all exponents are multiples of $p$; this happens exactly when some coefficient is not a $p$-th power, so $K$ is perfect iff $K = K^p$. Finite fields are perfect because the Frobenius map is injective on a finite field, hence surjective.

## Worked example

Check that $\mathbb{F}_p$ is perfect and find the Frobenius.

**Step 1.** The map $x \mapsto x^p$ is injective since $x^p = 0$ implies $x = 0$.

**Step 2.** A finite field makes an injective self-map surjective.

**Step 3.** Hence every element is a $p$-th power.

**Answer.** $\mathbb{F}_p$ is perfect, and the Frobenius is an automorphism.

**Check.** By Fermat's little theorem $x^p = x$ for all $x \in \mathbb{F}_p$, so the Frobenius is the identity.

### Counterexample

Not every field of characteristic $p$ is perfect, and the standard example is a function field. In $K = \mathbb{F}_p(t)$ the element $t$ is not a $p$-th power: a $p$-th power of a rational function has numerator and denominator with degrees divisible by $p$, while $t$ has degree $1$. The polynomial $x^p - t$ is irreducible but inseparable, since its derivative $px^{p-1}$ vanishes.
