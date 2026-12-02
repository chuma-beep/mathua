# Factoring by grouping

A four-term polynomial can sometimes be split into two pairs that share a binomial. The shared binomial is then one factor, and the leftover parts combine into the other.

## Split into two pairs

Group the first two terms and the last two terms. The split is not arbitrary: it is chosen so that each pair has a common monomial factor.

For a polynomial such as

\[
ax^3+akx^2+cx+ck,
\]

the first pair shares \(ax^2\) and the second shares \(c\). The pairing is visible once each pair is written with its factor pulled out.

## Factor each pair

Factor the greatest common factor from each pair separately:

\[
ax^2(x+k)+c(x+k).
\]

The two remaining parentheses must be identical. If they are not, either the pairing is wrong or the polynomial does not factor by grouping with integer coefficients. Swapping the middle terms is the usual repair.

## Take out the shared binomial

The shared binomial \((x+k)\) is a common factor of the two products, so

\[
ax^2(x+k)+c(x+k)=(x+k)(ax^2+c).
\]

A question that asks for the shared binomial wants \(x+k\), not the whole factorization. Read the wording: entering the other factor is a different expression and is not equivalent to it.

## Theorem (grouping factors four-term polynomials)

If $ax+ay+bx+by$ has a common factor in each pair, then $a(x+y)+b(x+y)=(a+b)(x+y)$; the method applies whenever the two pairs share a binomial factor.

## Proof

Distributivity gives $ax+ay=a(x+y)$ and $bx+by=b(x+y)$; the two terms now share $(x+y)$, so factoring it out gives the product. The identity is exact and reversible, so expanding the answer recovers the original four terms.

## Worked example

Factor $x^3+2x^2+3x+6$.

**Step 1.** $x^2(x+2)+3(x+2)$.

**Step 2.** $=(x+2)(x^2+3)$.

**Answer.** $(x+2)(x^2+3)$.

**Check.** Expanding gives $x^3+3x+2x^2+6$, the original.

### Common mistake

Grouping terms whose pairs do not share a binomial, then concluding the polynomial does not factor.
