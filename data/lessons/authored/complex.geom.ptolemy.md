# Ptolemy's inequality

Ptolemy's inequality holds for every four points and becomes an equality exactly when they are concyclic in order.

## The inequality

For four points \(a,b,c,d\), \(ac\cdot bd\le ab\cdot cd+bc\cdot da\), with distances written as moduli.

## Rectangle case

At the vertices of a rectangle the two products are equal, so the inequality is an equality.

## Equality

Equality forces the four points onto a common circle in the stated cyclic order.

To check your understanding, multiply opposite distances, use the diagonal and test concyclicity.

Ptolemy turns a metric inequality into a statement about four points on a circle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Ptolemy's inequality for four complex numbers)

For any four complex numbers,
$$\lvert z_1-z_3\rvert\,\lvert z_2-z_4\rvert\le\lvert z_1-z_2\rvert\,\lvert z_3-z_4\rvert+\lvert z_2-z_3\rvert\,\lvert z_1-z_4\rvert,$$
with equality exactly when the four points are concyclic in the right order.

## Proof

The algebraic identity
$$(z_1-z_3)(z_2-z_4)=(z_1-z_2)(z_3-z_4)+(z_2-z_3)(z_1-z_4)$$
holds by expanding both sides, since every cross term cancels. Taking moduli and using the triangle inequality gives the stated inequality. Equality in the triangle inequality requires the two summands to be nonnegative real multiples, which is precisely the condition that the four points lie on one circle in the stated order.

## Worked example

Take $z_1=0$, $z_2=1$, $z_3=1+i$, $z_4=i$, the vertices of a unit square.

**Step 1.** $\lvert z_1-z_3\rvert=\sqrt2$ and $\lvert z_2-z_4\rvert=\sqrt2$, so the left side is $2$.

**Step 2.** $\lvert z_1-z_2\rvert\lvert z_3-z_4\rvert=1\cdot1=1$ and $\lvert z_2-z_3\rvert\lvert z_1-z_4\rvert=1\cdot1=1$, so the right side is $2$.

**Answer.** Equality holds at $2=2$.

**Check.** The four points lie on the circle $\lvert z-\tfrac12-\tfrac12 i\rvert=\tfrac{\sqrt2}{2}$, so the equality case is the expected one.

### Common mistake

Expecting equality for every quadrilateral. For the rhombus $0,1,1+i\tfrac{3}{2}$-shaped example with unequal sides the strict inequality holds, because a rhombus is cyclic only when it is a square.
