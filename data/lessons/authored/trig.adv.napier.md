# Napier's analogies

Napier's analogies express half-angle tangents through side differences.

## The idea

Napier's analogies express half-angle tangents through side differences. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a right triangle, tan((A-B)/2)=(a-b)/(a+b). Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The sign of the numerator matches the larger opposite side. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Napier's rules for right spherical triangles)

In a right spherical triangle with legs $a, b$, hypotenuse $c$ and angles $A, B$ adjacent to the legs, $\cos c = \cos a\cos b$, and the five-part rule relates each part to its neighbours through sines and cosines of the complements.

## Proof

Apply the spherical law of cosines to the right triangle with $C = 90^\circ$: $\cos c = \cos a\cos b + \sin a\sin b\cos 90^\circ = \cos a\cos b$. The other rules follow by permuting the parts and using the supplementary relations among the angles, which convert the remaining spherical cosine identities into the mnemonic form.

## Worked example

A right spherical triangle has legs $a = 30^\circ$ and $b = 45^\circ$. Find the hypotenuse.

**Step 1.** $\cos c = \cos 30^\circ\cos 45^\circ = 0.8660\cdot0.7071 = 0.6124$.

**Step 2.** $c = \arccos(0.6124) \approx 52.24^\circ$.

**Step 3.** The hypotenuse exceeds each leg but is less than their sum, as spherical geometry requires.

**Answer.** $c \approx 52.24^\circ$.

**Check.** For small triangles the spherical formula approaches the Pythagorean relation; here $c^2 \approx 2729$ against $a^2 + b^2 = 2925$, and the spherical excess accounts for the difference.

### Counterexample

Napier's rules apply only to right spherical triangles, and using them for a plane triangle gives wrong values. In a plane right triangle with legs $30$ and $45$ units the hypotenuse is about $54.08$, not $52.24$ degrees, and the two quantities are not comparable at all. The rules are statements about angles on a sphere, and the units alone should prevent the confusion.
