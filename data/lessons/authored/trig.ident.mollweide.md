# Mollweide's formulas

Mollweide's formulas are consistency checks that combine sides and half-angles.

## The idea

Mollweide's formulas are consistency checks that combine sides and half-angles. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a right triangle the ratio (a+b)/c is a useful Mollweide quantity. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The numerator and denominator must both be positive. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Mollweide's equations)

In a triangle, $\frac{a + b}{c} = \frac{\cos\frac{A-B}{2}}{\sin\frac{C}{2}}$ and $\frac{a - b}{c} = \frac{\sin\frac{A-B}{2}}{\cos\frac{C}{2}}$.

## Proof

By the law of sines, $a = 2R\sin A$ and similarly for the other sides with the same circumradius $R$. Then $(a+b)/c = (\sin A + \sin B)/\sin C$. The sum-to-product formula gives $2\sin\frac{A+B}{2}\cos\frac{A-B}{2}$ over $2\sin\frac{C}{2}\cos\frac{C}{2}$, and since $A + B = \pi - C$, we have $\sin\frac{A+B}{2} = \cos\frac{C}{2}$, which cancels to give the first equation. The difference form is analogous.

## Worked example

Verify the first equation for an equilateral triangle of side $1$.

**Step 1.** All angles are $60^\circ$, so $A - B = 0$ and the right side is $\cos 0/\sin 30^\circ = 2$.

**Step 2.** The left side is $(1+1)/1 = 2$.

**Step 3.** Both agree, and the second equation gives $0$ on both sides.

**Answer.** The equation holds with value $2$.

**Check.** In an equilateral triangle $a + b = 2c$, and $\sin 30^\circ = 1/2$, so the ratio $2$ is forced.

### Counterexample

Mollweide's equations check a solved triangle for consistency and do not determine it, so treating them as a solution method is circular. Given two sides and the included angle, the equations involve the unknown angle difference and do not isolate it; the law of cosines is needed first. A consistency identity can detect an arithmetic error but cannot replace the construction.
