# Ptolemy's theorem

Ptolemy's theorem relates the diagonals and sides of a cyclic quadrilateral.

## The idea

Ptolemy's theorem relates the diagonals and sides of a cyclic quadrilateral. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a rectangle the product of the diagonals is a^2+b^2. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The diagonal product is at least twice the side product. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Ptolemy's theorem)

A quadrilateral is cyclic if and only if the product of its diagonals equals the sum of the products of its opposite sides: $AC\cdot BD = AB\cdot CD + BC\cdot AD$.

## Proof

For a cyclic quadrilateral, choose a point on the diagonal $AC$ dividing it so that the triangles formed are similar to triangles of the quadrilateral, using the equal inscribed angles. The similarity ratios give $AB\cdot CD = AC\cdot DX$ and $BC\cdot AD = AC\cdot BX$, and adding gives the product of the diagonals. Conversely, the equality forces the point to lie on $AC$ and the angles to align, producing the cyclic condition.

## Worked example

A cyclic quadrilateral has sides $3, 4, 5, 6$ in order and one diagonal $7$. Find the other.

**Step 1.** Ptolemy reads $7\cdot d = 3\cdot5 + 4\cdot6 = 15 + 24 = 39$.

**Step 2.** So $d = 39/7 \approx 5.571$.

**Step 3.** The value lies between the sides bounding it, as a diagonal should.

**Answer.** The other diagonal is $39/7$.

**Check.** Brahmagupta gives the area from the sides, and the two diagonals with the sides satisfy the same relation, consistent with the construction.

### Counterexample

The equality fails for a non-cyclic quadrilateral, so it is a genuine characterisation. A rectangle satisfies it: with sides $p, q$ both diagonals are $\sqrt{p^2+q^2}$, and the product is $p^2+q^2$, matching $pq + pq$ only when $p = q$. Wait, for a rectangle the opposite sides are $p,q,p,q$, giving $p\cdot p + q\cdot q = p^2 + q^2$, exactly the diagonal product. A rhombus with unequal diagonals fails it, being non-cyclic unless it is a square.
