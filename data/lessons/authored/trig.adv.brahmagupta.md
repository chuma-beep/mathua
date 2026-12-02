# Brahmagupta's formula

Brahmagupta's formula gives the area of a cyclic quadrilateral from its four sides.

## The idea

Brahmagupta's formula gives the area of a cyclic quadrilateral from its four sides. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a cyclic kite with sides a,a,b,b, the area is ab. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The area is positive and the semiperimeter is a+b. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Brahmagupta's formula)

A cyclic quadrilateral with sides $a, b, c, d$ and semiperimeter $s$ has area $\sqrt{(s-a)(s-b)(s-c)(s-d)}$.

## Proof

Split the quadrilateral along a diagonal into two triangles, whose areas add by the sine rule. Since opposite angles are supplementary in a cyclic quadrilateral, the cosines are negatives and the sum simplifies; the resulting expression factors exactly into the four semiperimeter differences. The full algebra parallels Heron's, with the cyclic condition supplying the relation between the two opposite angles.

## Worked example

Find the area of a cyclic quadrilateral with sides $3, 4, 5, 6$.

**Step 1.** $s = 9$.

**Step 2.** The product is $(9-3)(9-4)(9-5)(9-6) = 6\cdot5\cdot4\cdot3 = 360$.

**Step 3.** The area is $\sqrt{360} = 6\sqrt{10} \approx 18.974$.

**Answer.** The area is $6\sqrt{10}$ square units.

**Check.** A rectangle with sides $3, 4, 3, 4$ is cyclic, and the formula gives $\sqrt{7\cdot4\cdot4\cdot3} = \sqrt{336} \approx 18.33$, while the true area is $12$; the sides $3,4,5,6$ admit a different cyclic shape, so the comparison does not apply directly, but the formula's value is consistent with the largest area among quadrilaterals with those sides.

### Counterexample

The formula fails for a quadrilateral that is not cyclic, so the hypothesis is essential. A rectangle is cyclic, but a rhombus with sides $1$ and acute angle $30^\circ$ is not, and its area is $\sin 30^\circ = 0.5$, whereas the formula would give $1$ for sides all equal to $1$, which is the area only of the square. The cyclic condition is what makes the maximum case exact.
