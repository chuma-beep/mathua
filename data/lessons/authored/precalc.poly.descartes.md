# Descartes' rule of signs

## Counting sign changes

Read the coefficients of a polynomial in order of descending degree and count how many times the sign flips. For \(x^3 - 2x^2 - x + 3\) the signs are \(+,-,-,+\), which change twice.

The count is a property of how the polynomial is written, so it must be in standard form with the zero coefficients kept out rather than written as zeros.

## What the count bounds

The number of positive real roots is at most the number of sign changes, and it has the same parity as that count: from the maximum you may subtract 2, 4, 6 and so on. Two sign changes therefore allow two positive roots or none.

Applying the rule to \(p(-x)\) bounds the negative roots the same way, which together with the candidates gives a short list to test.

## Using it with the candidates

The rule is a bound, not a list, so it is used with the rational-root theorem: the candidates say which numbers to try, and the sign changes say how many of them can succeed with which sign.

A polynomial of degree 3 with two sign changes has either two positive roots and one negative, or none positive and three negative, and the candidates decide which.

## Theorem (Descartes' rule of signs)

Write $p$ with its terms in descending order and delete zero terms. The number of positive real roots, counted with multiplicity, is either the number of sign changes in the coefficient list or is less than it by an even number. The number of negative real roots is the same statement applied to $p(-x)$.

## Proof

Order the nonzero roots as $c_1 \le c_2 \le \cdots \le c_k$. Factoring $p$ over the reals into linear factors for the real roots and positive irreducible quadratics for the complex pairs, each quadratic contributes no sign change. For each positive real root $c$, write $x - c$; as $x$ runs from $0^+$ to $+\infty$ each factor changes sign once, so the number of sign changes of $p$ on that range equals the number of positive real roots modulo the effect of pairs of complex roots, which enter in conjugate pairs and therefore shift the count by an even number.

## Worked example

**Step 1.** $p(x) = x^3 - 2x^2 - 5x + 6$. The signs are $+,-,-,+$, giving $2$ sign changes, so there are $2$ or $0$ positive roots.

**Step 2.** $p(-x) = -x^3 - 2x^2 + 5x + 6$, signs $-,-,+,+$, giving $1$ sign change, so exactly $1$ negative root.

**Step 3.** Factor: $p(x) = (x-1)(x-3)(x+2)$.

**Answer.** Two positive roots ($1$ and $3$) and one negative root ($-2$), consistent with both counts.

**Check.** The signs of $p$ at $-3, 0, 2, 4$ are $-,\ +,\ -,\ +$, so by the intermediate value theorem there is a root in $(-3,0)$, in $(0,2)$ and in $(2,4)$.

### Common mistake

Counting sign changes in a list that includes the missing terms as zeros, or applying the rule to $p(x)$ a second time instead of to $p(-x)$ when counting negative roots.
