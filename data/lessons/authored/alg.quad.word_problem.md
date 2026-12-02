# Quadratic word problems about area

An area problem becomes quadratic when a rectangle's length is described in terms of its width. The equation comes from multiplying two expressions for the sides, and the geometry decides which root is allowed.

## Name the width

Let \(w\) be the width in meters. Translate the sentence about the length into an expression in \(w\): a length that is some meters more than a multiple of the width has the form \(mw+d\).

The area is the product of the two sides, so

\[
w(mw+d)=A.
\]

Naming the variable is not decoration. It fixes what the answer means and prevents the common mistake of solving for the length when the question asks for the width.

## Build the equation

Expand the product and move the area to the same side:

\[
mw^2+dw-A=0.
\]

This is a quadratic in \(w\). The coefficients are small integers because the problem was built from integer sides, so factoring is often faster than the formula. Both roots solve the equation, but only one describes a rectangle.

## Reject the negative root

A width cannot be negative. The product of the roots is negative because the constant term \(-A\) is negative, so the roots have opposite signs: precisely one is positive.

That positive root is the width. The negative root is a solution of the algebra but not of the geometry, and the explanation should say so rather than leave it unexplained.

Check the answer by rebuilding the length and multiplying: the area must be the number stated in the question.

## Theorem (translating a word problem into a quadratic)

A quantity described by a product or an area often leads to a quadratic; after solving, only roots that satisfy the physical constraints (positive lengths, whole numbers, a stated range) are kept.

## Proof

The translation step produces an equation $ax^2+bx+c=0$ whose solutions are the only numerical candidates. The model imposes extra conditions such as $x>0$, and each candidate must be tested against them; discarding candidates that violate the model is part of the solution, not an optional tidy-up.

## Worked example

**Step 1.** A rectangle has length 3 more than its width and area 40: $w(w+3)=40$.
**Step 2.** $w^2+3w-40=0$, so $w=\tfrac{-3\pm\sqrt{169}}{2}=5$ or $-8$.
**Step 3.** Width must be positive, so $w=5$ and the length is 8.

**Answer.** width 5, length 8.

**Check.** $5\cdot8=40$ and $8-5=3$.

### Common mistake

keeping the negative root, which would give a negative width.
