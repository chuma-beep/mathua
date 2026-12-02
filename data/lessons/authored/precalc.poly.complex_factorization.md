# Factoring over the complex numbers

Every polynomial with real coefficients factors into linear factors over the complex numbers. Complex roots occur in conjugate pairs, and the factor count follows the degree.

## Linear factors over the complex numbers

A real polynomial of degree n has exactly n linear factors when complex factors are allowed. A real root a contributes x minus a. A conjugate pair a plus or minus b i contributes the quadratic x minus a squared plus b squared.

## Counting the factors

Count one linear factor for each real root and two for each complex conjugate pair. The total equals the degree of the polynomial. A cubic with one real root and one complex pair therefore has three linear factors.

## Reconstructing the polynomial

Multiplying the linear factors returns the original polynomial up to a constant. The sum of the roots and the product of the roots follow from Vieta. Both are useful checks on a factorisation.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

## Theorem (real polynomials factor into linear and quadratic factors)

Every polynomial with real coefficients of positive degree factors over $\mathbb R$ as a constant times a product of linear factors $(x-r)$ and irreducible quadratics $x^2+px+q$ with $p^2-4q<0$. Non-real roots occur in conjugate pairs.

## Proof

The fundamental theorem of algebra gives a full factorisation over $\mathbb C$. Because the coefficients are real, conjugation fixes the polynomial, so whenever $z$ is a root its conjugate is too. Grouping $(x-z)(x-\bar z)=x^2-2\operatorname{Re}(z)x+|z|^2$, a real quadratic with discriminant $4\operatorname{Re}(z)^2-4|z|^2=-4\operatorname{Im}(z)^2<0$. Real roots contribute linear factors.

## Worked example

**Step 1.** Take $p(x)=x^4+4$.

**Step 2.** Add and subtract $4x^2$: $x^4+4x^2+4-4x^2$.

**Step 3.** Recognise two squares: $(x^2+2)^2-(2x)^2$.

**Step 4.** Factor as a difference of squares: $(x^2-2x+2)(x^2+2x+2)$.

**Step 5.** Check discriminants: $4-8=-4<0$ and $4-8=-4<0$, so both quadratics are irreducible.

**Answer.** $x^4+4=(x^2-2x+2)(x^2+2x+2)$, with no real roots.

**Check.** At $x=0$ both sides give $4$; at $x=1$ the right side is $(1)(5)=5$ and the left is $5$.

### Common mistake

Concluding from irreducibility over $\mathbb R$ that the polynomial has no factorisation at all. It factors; the factors simply have no real roots.
