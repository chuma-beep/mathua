# The half-side formulas

The half-side formulas express half-angle quantities through the semiperimeter.

## The idea

The half-side formulas express half-angle quantities through the semiperimeter. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a right triangle, compute s=(a+b+c)/2 and r=(a+b-c)/2. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The inradius must be positive. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Half-side formulas)

In a triangle, $\tan\frac{A}{2} = \frac{r}{s-a}$, where $r$ is the inradius and $s$ the semiperimeter, and equivalently $\sin\frac{A}{2} = \sqrt{\frac{(s-b)(s-c)}{bc}}$.

## Proof

The incenter lies at distance $r$ from each side, and the two tangents from a vertex to the incircle have equal length $s-a$. The right triangle formed by the vertex, the incenter and the tangency point has opposite side $r$ and adjacent side $s-a$, giving the tangent formula. The sine form follows from the half-angle identity applied to the law of cosines expression for $\cos A$.

## Worked example

For the triangle with sides $5, 6, 7$, find $\tan(A/2)$ where $A$ is opposite $5$.

**Step 1.** $s = 9$, so $s - a = 4$.

**Step 2.** The area is $6\sqrt6$, so $r = \text{area}/s = \frac{6\sqrt6}{9} = \frac{2\sqrt6}{3}$.

**Step 3.** $\tan(A/2) = \frac{2\sqrt6/3}{4} = \frac{\sqrt6}{6} \approx 0.408$.

**Answer.** $\tan(A/2) = \sqrt6/6$.

**Check.** $\tan(A/2) = \sin A/(1+\cos A)$ with $\cos A = (36+49-25)/84 = 5/7$ and $\sin A = 2\cdot\text{area}/(bc) = \frac{12\sqrt6}{42} = \frac{2\sqrt6}{7}$, giving $\frac{2\sqrt6/7}{12/7} = \frac{\sqrt6}{6}$, agreeing.

### Counterexample

The half-angle tangent is not the tangent of half the side, and the notation invites a unit error. The quantity $A/2$ is an angle in radians or degrees, not a length, so $\tan(A/2)$ has no units while $a/2$ is a length. Mixing them in a formula produces a dimensionally meaningless expression, and the half-side name refers to the tangent lengths $s-a$, not to the angle measure.
