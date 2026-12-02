# Spherical excess and area

Spherical excess measures how far the angles of a spherical triangle exceed 180 degrees.

## The idea

Spherical excess measures how far the angles of a spherical triangle exceed 180 degrees. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

Compute E=A+B+C-180 degrees. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

A nondegenerate spherical triangle has positive excess. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Spherical excess and area)

A spherical triangle on a sphere of radius $R$ has area $R^2 E$, where the excess $E = A + B + C - \pi$ is the amount by which its angle sum exceeds a half-turn. The excess is positive for every non-degenerate spherical triangle.

## Proof

The area of a spherical lune with angle $A$ is $2AR^2$, since a full turn gives the whole sphere of area $4\pi R^2$. Covering the sphere by the three lunes determined by the triangle and its antipodal copy, and counting the triangle twice and the antipodal triangle twice, gives $4\pi R^2 + 4\cdot\text{area} = 2R^2(A+B+C)$. Solving yields area $= R^2(A+B+C-\pi)$.

## Worked example

A spherical triangle has angles $70^\circ$, $80^\circ$ and $90^\circ$ on a sphere of radius $1$.

**Step 1.** Converting, the sum is $4.1888$ rad.

**Step 2.** The excess is $4.1888 - \pi \approx 1.0472$ rad, that is $60^\circ$.

**Step 3.** The area is $1^2\cdot1.0472 \approx 1.047$ square units.

**Answer.** The area is about $1.047$ on the unit sphere.

**Check.** The value is $1/12$ of the sphere's area $4\pi \approx 12.566$, consistent with an excess of $60^\circ$ out of $720^\circ$.

### Counterexample

The excess is not the difference from $180^\circ$ in degrees applied directly to the area formula, and mixing units corrupts the result. Using $E = 60$ instead of $60\pi/180$ gives an area $60$ times too large. The formula requires radians, because the lune area $2AR^2$ uses the angle in radians.
