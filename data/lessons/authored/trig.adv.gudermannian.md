# The Gudermannian function

The Gudermannian function connects circular angles with hyperbolic values.

## The idea

The Gudermannian function connects circular angles with hyperbolic values. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For x=ln k, tan(gd x)=sinh(ln k)=(k^2-1)/(2k). Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The tangent can be less than, equal to or greater than one. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (The Gudermannian function)

The Gudermannian $\operatorname{gd}(x) = \arctan(\sinh x)$ maps $\mathbb{R}$ onto $(-\pi/2,\pi/2)$ and satisfies $\sin(\operatorname{gd} x) = \tanh x$, $\cos(\operatorname{gd} x) = \operatorname{sech} x$, $\tan(\operatorname{gd} x) = \sinh x$.

## Proof

Let $\theta = \arctan(\sinh x)$. Then $\tan\theta = \sinh x$, and the Pythagorean identity in the form $\cos\theta = 1/\sqrt{1+\tan^2\theta}$ gives $\cos\theta = 1/\sqrt{1+\sinh^2 x} = \operatorname{sech} x$ since $\cosh^2 - \sinh^2 = 1$. Dividing gives $\sin\theta = \tanh x$, and the range follows from the arctangent.

## Worked example

Compute the Gudermannian at $x = 1$.

**Step 1.** $\sinh 1 \approx 1.1752$.

**Step 2.** $\operatorname{gd}(1) = \arctan(1.1752) \approx 0.8658$ rad.

**Step 3.** $\tanh 1 \approx 0.7616$, and $\sin(0.8658) \approx 0.7616$.

**Answer.** $\operatorname{gd}(1) \approx 0.8658$ rad, or about $49.6^\circ$.

**Check.** The sine of the angle equals $\tanh 1$, as the theorem requires, confirming the relation numerically.

### Counterexample

The Gudermannian is not the inverse hyperbolic tangent, although both involve $\tanh$. The inverse $\operatorname{artanh}$ maps $(-1,1)$ to $\mathbb{R}$, while $\operatorname{gd}$ maps $\mathbb{R}$ to a bounded interval; composing them in the wrong order gives a domain error. The relation is $\sin(\operatorname{gd} x) = \tanh x$, not equality of the functions.
