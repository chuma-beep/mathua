# Exsecant and excosecant

The exsecant is secant minus one and measures the part of the secant beyond the unit circle.

## The idea

The exsecant is secant minus one and measures the part of the secant beyond the unit circle. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a right triangle, exsec=(c-a)/a. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The exsecant is positive for acute angles. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (The exsecant and its bound)

The exsecant is $\operatorname{exsec}\theta = \sec\theta - 1$. For $0 \le \theta < \pi/2$ it is nonnegative and increasing, with $\operatorname{exsec}0 = 0$, and it grows without bound as $\theta \to \pi/2$. The versine is $\operatorname{vers}\theta = 1 - \cos\theta \in [0,2]$.

## Proof

On $[0,\pi/2)$ the cosine decreases from $1$ to $0$, so its reciprocal increases from $1$ to $+\infty$; subtracting $1$ preserves monotonicity and gives the values. The versine statement follows because the cosine ranges over $[0,1]$ there and over $[-1,1]$ in general, so $1 - \cos$ ranges over $[0,2]$.

## Worked example

Compute the exsecant and versine at $\theta = \pi/3$.

**Step 1.** $\sec(\pi/3) = 2$, so the exsecant is $1$.

**Step 2.** $\cos(\pi/3) = 1/2$, so the versine is $1/2$.

**Step 3.** Both are in their expected ranges.

**Answer.** $\operatorname{exsec}(\pi/3) = 1$ and $\operatorname{vers}(\pi/3) = 1/2$.

**Check.** The identity $\operatorname{exsec}\theta + \operatorname{vers}\theta = \sec\theta - \cos\theta$ holds: $1 + 1/2 = 1.5$ and $2 - 0.5 = 1.5$.

### Counterexample

These functions were designed for numerical accuracy near zero, and their small-angle behaviour is the point. For $\theta = 0.001$ the secant rounds to $1.0000005$ in single precision, losing the information, while the exsecant is about $5\times10^{-7}$ and keeps it. Using them outside their small-angle purpose gains nothing and obscures the geometry.
