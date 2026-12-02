# Chebyshev polynomials of the second kind

Chebyshev polynomials of the second kind satisfy a three-term recurrence.

## The idea

Chebyshev polynomials of the second kind satisfy a three-term recurrence. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

Use U_0=1, U_1=2x and U_{n+1}=2xU_n-U_{n-1}. Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The leading coefficient is 2^n. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Chebyshev polynomials of the second kind)

The polynomials $U_n$ defined by $U_n(\cos\theta) = \frac{\sin((n+1)\theta)}{\sin\theta}$ satisfy $U_0 = 1$, $U_1 = 2x$ and $U_{n+1} = 2xU_n - U_{n-1}$. They have degree $n$ and leading coefficient $2^n$.

## Proof

Use the sum formula for $\sin((n+2)\theta) + \sin(n\theta) = 2\cos\theta\sin((n+1)\theta)$, divide by $\sin\theta$, and identify the defining ratio to obtain the recurrence. Induction gives the degree and leading coefficient from the multiplication by $2x$.

## Worked example

Compute $U_2$ and check its defining property.

**Step 1.** $U_2 = 2x\cdot2x - 1 = 4x^2 - 1$.

**Step 2.** At $x = \cos\theta$, this is $4\cos^2\theta - 1 = \frac{\sin 3\theta}{\sin\theta}$.

**Step 3.** With $\theta = \pi/6$ both sides equal $4\cdot\frac34 - 1 = 2$.

**Answer.** $U_2(x) = 4x^2 - 1$.

**Check.** $\frac{\sin(\pi/2)}{\sin(\pi/6)} = \frac{1}{1/2} = 2$, matching the polynomial value.

### Counterexample

The ratio defining $U_n$ is undefined where $\sin\theta = 0$, so the identity does not extend to the endpoints of the interval. At $x = \pm1$ the formula $\sin((n+1)\theta)/\sin\theta$ has a removable singularity, and the polynomial value is the limit $U_n(1) = n+1$. Treating the ratio as valid at the endpoint produces $0/0$.
