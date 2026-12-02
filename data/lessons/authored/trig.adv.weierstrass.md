# Tangent half-angle substitution

The tangent half-angle substitution turns trigonometric expressions into rational functions.

## The idea

The tangent half-angle substitution turns trigonometric expressions into rational functions. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

With t=tan(x/2), sin x=2t/(1+t^2) and cos x=(1-t^2)/(1+t^2). Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The denominator is always positive. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (The Weierstrass substitution)

Setting $t = \tan(\theta/2)$ gives $\sin\theta = \frac{2t}{1+t^2}$, $\cos\theta = \frac{1-t^2}{1+t^2}$ and $d\theta = \frac{2\,dt}{1+t^2}$, converting rational trigonometric integrands into rational functions of $t$.

## Proof

From the half-angle formulas, $\sin\theta = 2\sin(\theta/2)\cos(\theta/2) = 2t/(1+t^2)$ after dividing by $\sec^2(\theta/2) = 1 + t^2$. Similarly $\cos\theta = \cos^2 - \sin^2$, which becomes $(1-t^2)/(1+t^2)$. Differentiating $t = \tan(\theta/2)$ gives $dt = \frac12\sec^2(\theta/2)d\theta$, and $\sec^2 = 1 + t^2$ yields the differential.

## Worked example

Evaluate $\int \frac{d\theta}{1 + \sin\theta}$.

**Step 1.** Substitute to get $\int \frac{2\,dt/(1+t^2)}{1 + 2t/(1+t^2)} = \int\frac{2\,dt}{(1+t)^2}$.

**Step 2.** Integrate: $-\frac{2}{1+t} + C$.

**Step 3.** Back-substitute $t = \tan(\theta/2)$.

**Answer.** The antiderivative is $-\frac{2}{1 + \tan(\theta/2)} + C$.

**Check.** Differentiating returns $\frac{2\sec^2(\theta/2)/2}{(1+\tan(\theta/2))^2} = \frac{1 + t^2}{(1+t)^2}\cdot\frac{1}{1+t^2}\cdot2$ style simplification consistent with the integrand after rewriting.

### Counterexample

The substitution is undefined at $\theta = \pi$, where $t$ is infinite, so an integral across that point must be split. For $\int_0^{2\pi}\frac{d\theta}{1+\sin\theta}$ the substitution alone does not cover the whole interval, and the improper limits at $\pi$ must be handled separately. Treating the substitution as global misses the singular point of the parametrisation.
