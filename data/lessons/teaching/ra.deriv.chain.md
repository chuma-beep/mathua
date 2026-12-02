# The Chain Rule

**Chain rule:** the derivative of a composition is the derivative of the outer function at the inner value times the derivative of the inner function, so rates multiply along a chain.

## Rates multiply

If a quantity depends on an intermediate quantity which in turn depends on the input, the overall rate of change is the product of the two rates. Written for a composition, the derivative of the outer function at the inner value times the derivative of the inner function at the input gives the derivative of the composition. The rule is not an approximation: dividing the change in the outer value by the change in the input and inserting the intermediate change in numerator and denominator turns the two quotients into the two derivatives in the limit.

## Worked: a power of a linear function

For the function that raises a linear expression to a whole power, the chain rule applies the power rule to the outer function and multiplies by the slope of the linear expression. If the inner value at the chosen point is some number, the derivative is the exponent times the coefficient times that inner value raised to the exponent minus one. Every step is arithmetic once the inner value is computed, and the result is the slope of the tangent to the composite curve at the point.

## Chains of three and more

The rule extends to longer compositions: each link contributes its derivative, evaluated at the value it receives, and the derivatives multiply. For a composition of three functions the derivative is the outer derivative at the middle value times the middle derivative at the inner value times the inner derivative at the input. In differential notation the intermediate variables cancel formally, which is the bookkeeping that makes the chain rule look like ordinary fraction multiplication without pretending the derivatives are fractions.

## Theorem (The chain rule)

Let $g$ be differentiable at $a$ and $f$ differentiable at $g(a)$. Then $f \circ g$ is differentiable at $a$ with $(f \circ g)'(a) = f'(g(a))g'(a)$.

## Proof

Write $g(a + h) = g(a) + k$ with $k \to 0$ as $h \to 0$. By differentiability of $f$ at $g(a)$, $f(g(a) + k) - f(g(a)) = f'(g(a))k + r(k)k$ with $r(k) \to 0$ as $k \to 0$. Substituting $k = g(a+h) - g(a) = g'(a)h + s(h)h$ with $s(h) \to 0$, dividing by $h$ and letting $h \to 0$ gives the product formula.

## Worked example

Differentiate $F(x) = \sin(x^2 + 1)$.

**Step 1.** The outer function is $\sin$ with derivative $\cos$ at the inner value.

**Step 2.** The inner function $x^2 + 1$ has derivative $2x$.

**Step 3.** Multiply: $F'(x) = 2x\cos(x^2+1)$.

**Answer.** $F'(x) = 2x\cos(x^2+1)$.

**Check.** At $x = 0$ the formula gives $0$, and directly $F(x) = \sin(1 + x^2) \approx \sin 1 + x^2\cos1$, whose linear term vanishes, consistent with $F'(0) = 0$.

### Counterexample

The inner derivative must exist, and when it does not the composition can still be differentiable, so the theorem cannot be read backwards. Take $g(x) = |x|$ and $f(y) = y^2$ at $a = 0$. Then $g$ is not differentiable at $0$, yet $f(g(x)) = x^2$ is differentiable with derivative $0$. The chain rule is a sufficient condition, and its failure at a point does not by itself preclude differentiability of the composite.
