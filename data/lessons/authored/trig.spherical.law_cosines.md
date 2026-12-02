# The spherical law of cosines

The spherical law of cosines extends the planar cosine rule to great-circle triangles.

## The idea

The spherical law of cosines extends the planar cosine rule to great-circle triangles. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

Compute cos c = cos a cos b + sin a sin b cos C. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The result must lie between minus one and one. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Spherical law of cosines)

For a spherical triangle with sides $a, b, c$ (as angles at the centre) and angle $C$ opposite $c$, $\cos c = \cos a\cos b + \sin a\sin b\cos C$.

## Proof

Place the triangle on the unit sphere with vertex $C$ at the north pole and sides along great circles. The two other vertices have coordinates determined by $a$, $b$ and the dihedral angle $C$. Computing the dot product of the two position vectors in two ways, once from the coordinates and once from the angle between them, gives the formula; the Euclidean law corresponds to the small-angle limit.

## Worked example

A spherical triangle has $a = b = 60^\circ$ and $C = 90^\circ$. Find $c$.

**Step 1.** $\cos c = \cos 60^\circ\cos 60^\circ + \sin 60^\circ\sin 60^\circ\cdot0$.

**Step 2.** That is $\frac12\cdot\frac12 = \frac14$.

**Step 3.** $c = \arccos(0.25) \approx 75.52^\circ$.

**Answer.** $c \approx 75.52^\circ$.

**Check.** The side exceeds either of the equal sides' projections but is less than $a + b = 120^\circ$, consistent with the spherical triangle inequality.

### Counterexample

The Euclidean law would give $c = \sqrt{a^2+b^2}$ in angular units, which fails on a sphere. For $a = b = 60^\circ$ and $C = 90^\circ$ the Euclidean analogue suggests $84.85^\circ$, while the true side is $75.52^\circ$. The curvature shortens the side, and using the planar formula overestimates every non-degenerate spherical triangle.
