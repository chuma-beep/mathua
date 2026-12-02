# Partial fractions with irreducible quadratic factors

An irreducible quadratic factor needs a linear numerator. The discriminant tells whether the quadratic can be factored over the reals.

## Irreducible quadratic factors

The decomposition includes a term whose numerator is linear. The denominator is the irreducible quadratic. A repeated quadratic factor needs one term for each power.

## Clearing denominators

Multiply by the full denominator and collect like powers. The resulting identity determines the linear numerator and the other constants. Substituting the roots of the linear factors simplifies the system.

## The discriminant

A negative discriminant means the quadratic has no real roots and is irreducible over the reals. A zero discriminant gives a repeated linear factor. A positive discriminant permits two linear factors.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (irreducible quadratic factors)

For a factor $x^2+px+q$ with negative discriminant, the numerator in the decomposition is linear:
$$ \frac{N(x)}{D(x)}=\frac{Bx+C}{x^2+px+q}+(\text{other terms}), $$
and the coefficients are unique.

## Proof

Multiply by $D(x)$ and reduce modulo $x^2+px+q$, using $x^2\equiv-px-q$. The remainder of $N$ modulo the quadratic has degree at most one, say $Bx+C$, and the quotient contributes only to the other terms. Reduction modulo each coprime factor is a ring isomorphism (Chinese remainder theorem over $\mathbb R[x]$), so the pair $(B,C)$ is uniquely determined.

## Worked example

Decompose $\dfrac{x}{(x^2+1)(x-1)}$.

**Step 1.** Set $\dfrac{x}{(x^2+1)(x-1)}=\dfrac{Bx+C}{x^2+1}+\dfrac{A}{x-1}$.

**Step 2.** Multiply: $x=(Bx+C)(x-1)+A(x^2+1)$.

**Step 3.** $x=1$: $1=2A$, so $A=\dfrac12$.

**Step 4.** Compare $x^2$: left $0$, right $B+A$, so $B=-\dfrac12$. Compare constants: left $0$, right $-C+A$, so $C=\dfrac12$.

**Step 5.** Check the $x$ coefficient: left $1$, right $-B+C=\dfrac12+\dfrac12=1$.

**Answer.** $\dfrac{x}{(x^2+1)(x-1)}=\dfrac{\tfrac12-\tfrac12x}{x^2+1}+\dfrac{\tfrac12}{x-1}$.

**Check.** At $x=2$: left $\dfrac{2}{5}=0.4$; right $\dfrac{\frac12-1}{5}+\dfrac{\tfrac12}{1}=-\dfrac{1}{10}+\dfrac12=0.4$.

### Common mistake

Writing a constant numerator over an irreducible quadratic. The numerator must be linear, otherwise the two sides cannot match in degree.
