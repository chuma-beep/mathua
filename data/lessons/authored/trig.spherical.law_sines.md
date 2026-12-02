# The spherical law of sines

The spherical law of sines relates the sines of sides and opposite angles.

## The idea

The spherical law of sines relates the sines of sides and opposite angles. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

Solve sin b = sin B sin a / sin A for the requested sine. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The result is a sine, so it must lie between zero and one. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Spherical law of sines)

In a spherical triangle, $\frac{\sin a}{\sin A} = \frac{\sin b}{\sin B} = \frac{\sin c}{\sin C}$, where sides are measured as central angles and $A, B, C$ are the angles of the triangle.

## Proof

Drop a perpendicular from a vertex to the opposite side, splitting the triangle into two right spherical triangles. Applying Napier's rules to each and eliminating the common perpendicular gives the ratio for two of the sides, and repetition gives all three. The ratio is symmetric in the three vertices.

## Worked example

A spherical triangle has $a = 40^\circ$, $A = 60^\circ$ and $B = 80^\circ$. Find $b$.

**Step 1.** The common ratio is $\sin 40^\circ/\sin 60^\circ \approx 0.6428/0.8660 \approx 0.7422$.

**Step 2.** Then $\sin b = 0.7422\sin 80^\circ \approx 0.7310$.

**Step 3.** $b = \arcsin(0.7310) \approx 46.98^\circ$ or its supplement $133.02^\circ$.

**Answer.** $b \approx 46.98^\circ$ or $133.02^\circ$, subject to the triangle inequalities.

**Check.** Only the acute value keeps $a + b + c$ below the possible range for the remaining side, so the geometry selects it once $c$ is known.

### Counterexample

Unlike the planar case, the spherical law of sines can admit two solutions, and taking the principal arcsine silently selects one. For the data above the obtuse value also satisfies the sine equation and may be consistent with a different triangle. The ambiguity is genuine, and the planar intuition that the law determines the triangle uniquely does not carry over.
