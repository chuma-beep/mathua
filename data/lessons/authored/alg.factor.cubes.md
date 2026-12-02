# Sum and difference of cubes

A cube plus a cube and a cube minus a cube each factor into a linear factor and a quadratic factor. The patterns are similar but not identical, and the sign inside the quadratic is the part that is easy to get wrong.

## Recognize the cubes

Write each term as a cube. The number 8 is \(2^3\), 27 is \(3^3\), and \(x^3\) is already a cube. A sum has the form

\[
x^3+n^3,
\]

and a difference has the form

\[
x^3-n^3.
\]

The exponent in the quadratic factor is always two, and its constant is \(n^2\). That constant is positive in both patterns.

## Apply the pattern

The factorizations are

\[
x^3+n^3=(x+n)(x^2-nx+n^2)
\]

and

\[
x^3-n^3=(x-n)(x^2+nx+n^2).
\]

The linear factor keeps the sign of the original expression. The middle term of the quadratic takes the opposite sign, and the last term is always positive. Multiplying the two factors back is the reliable check.

## Which factor the question wants

These questions ask for one factor, not the whole factorization. Read the wording: "the quadratic factor" means \(x^2\mp nx+n^2\), and "the linear factor" means \(x\pm n\). The two are different expressions, so the grader can tell them apart.

If the question asks for the quadratic factor, the answer starts with \(x^2\), never with \(x\).

## Theorem (sum and difference of cubes)

$a^3-b^3=(a-b)(a^2+ab+b^2)$ and $a^3+b^3=(a+b)(a^2-ab+b^2)$ over any commutative ring.

## Proof

Expand the first product: $a^3+a^2b+ab^2-a^2b-ab^2-b^3=a^3-b^3$, all cross terms cancelling. The second follows by replacing $b$ with $-b$ in the first identity, since $(-b)^3=-b^3$ and the quadratic factor becomes $a^2-ab+b^2$.

## Worked example

Factor $8x^3-27$.

**Step 1.** Recognise $8x^3=(2x)^3$ and $27=3^3$.

**Step 2.** Apply the difference formula with $a=2x$, $b=3$: $(2x-3)(4x^2+6x+9)$.

**Step 3.** The quadratic factor has discriminant $36-144<0$, so it does not factor further over the reals.

**Answer.** $(2x-3)(4x^2+6x+9)$.

**Check.** Expanding: $8x^3+12x^2+18x-12x^2-18x-27=8x^3-27$.

### Common mistake

Writing the quadratic factor as $a^2+2ab+b^2$, which is the square of $a+b$ and gives the wrong expansion.
