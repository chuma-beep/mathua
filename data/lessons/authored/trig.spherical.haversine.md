# The haversine formula

The haversine is half the versine and appears in great-circle distance formulas.

## The idea

The haversine is half the versine and appears in great-circle distance formulas. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

Compute hav(theta)=(1-cos theta)/2. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The haversine is between zero and one. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (The haversine formula)

For two points on a sphere of radius $R$ with latitude and longitude $(\phi_1, \lambda_1)$ and $(\phi_2, \lambda_2)$, the central angle $\Delta\sigma$ satisfies $\operatorname{hav}\Delta\sigma = \operatorname{hav}(\phi_2-\phi_1) + \cos\phi_1\cos\phi_2\operatorname{hav}(\lambda_2-\lambda_1)$, with $\operatorname{hav}\theta = \sin^2(\theta/2)$. The distance is $R\Delta\sigma$.

## Proof

The spherical law of cosines gives $\cos\Delta\sigma = \sin\phi_1\sin\phi_2 + \cos\phi_1\cos\phi_2\cos(\Delta\lambda)$. Rewriting both sides with the half-angle identity $\operatorname{hav}\theta = (1 - \cos\theta)/2$ turns the products into the haversine form, which is numerically stable for small separations because it avoids subtracting nearly equal cosines.

## Worked example

Find the distance between $(\phi_1, \lambda_1) = (0^\circ, 0^\circ)$ and $(0^\circ, 1^\circ)$ on the Earth with $R = 6371$ km.

**Step 1.** $\operatorname{hav}(\Delta\sigma) = 0 + 1\cdot1\cdot\operatorname{hav}(1^\circ)$.

**Step 2.** $\operatorname{hav}(1^\circ) = \sin^2(0.5^\circ) \approx 7.615\times10^{-5}$.

**Step 3.** So $\Delta\sigma \approx 2\arcsin(\sqrt{7.615\times10^{-5}}) \approx 0.017453$ rad.

**Answer.** The distance is about $111.19$ km.

**Check.** One degree of latitude at the equator is $2\pi R/360 \approx 111.19$ km, matching.

### Counterexample

The planar distance formula does not approximate well over long distances, and using it for large separations fails. Between the equator and the pole, the planar difference of latitudes suggests $111.19$ km per degree as usual, but the true great-circle quarter circumference is $\pi R/2 \approx 10007$ km for $90^\circ$. The formula is only a local approximation, and the haversine remains exact.
