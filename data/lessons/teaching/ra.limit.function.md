# The Limit of a Function

**Limit of a function:** the value a function approaches as its input approaches a point, defined so that the output can be held within any positive distance of the limit by keeping the input close enough to the point, but not equal to it.

## The epsilon-delta definition

The limit of a function at a point c is the number L such that for every positive epsilon there is a positive delta with the following property: whenever the input is within delta of c and is not equal to c, the output is within epsilon of L. The order of the quantifiers is the same as for sequences, with epsilon first and delta allowed to depend on it. The punctured condition that the input is not equal to c is what makes the limit ignore the value, or even the definition, of the function at the point itself.

## Worked: a linear function

For the linear function which sends x to m x plus b with m nonzero, the output difference from the value at two is m times the input difference from two. So the condition that the output be within epsilon of the value at two becomes the condition that the input be within epsilon over m of two. The largest delta that works is therefore epsilon divided by the slope. This is why, for straight lines, delta shrinks as epsilon shrinks and as the line gets steeper.

## Uniqueness and locality

A function has at most one limit at a point, because two different limits would need disjoint neighbourhoods of the output while the inputs approach the same point. The limit is local: only the behaviour of the function near the point matters, and changing the function far away, or at the point itself, does not change the limit. One-sided limits restrict the input to approach from the left or the right, and the two-sided limit exists exactly when both one-sided limits exist and agree.

## Theorem (Function limits are unique)

Let $f : X \to \mathbb{R}$ and let $a$ be a limit point of $X$. If $f(x) \to L$ and $f(x) \to M$ as $x \to a$, then $L = M$.

## Proof

Suppose $L \ne M$ and put $r = |L - M| > 0$. Choose $\delta_1$ with $0 < d(x,a) < \delta_1$ implying $|f(x) - L| < r/2$, and $\delta_2$ similarly for $M$. Since $a$ is a limit point there is $x$ with $0 < d(x,a) < \min(\delta_1,\delta_2)$, and then $r = |L - M| \le |L - f(x)| + |f(x) - M| < r$, a contradiction.

## Worked example

Compute $\lim_{x \to 3} \frac{x^2 - 9}{x - 3}$.

**Step 1.** Factor the numerator: $x^2 - 9 = (x-3)(x+3)$.

**Step 2.** For $x \ne 3$ the quotient equals $x + 3$.

**Step 3.** As $x \to 3$ this tends to $6$.

**Answer.** The limit is $6$, and $f(3)$ is undefined, which does not matter for a limit.

**Check.** At $x = 3.01$ the quotient is $6.01$ and at $x = 2.99$ it is $5.99$, both near $6$.

### Counterexample

In several variables a limit can fail to exist even when all straight-line approaches agree. For $f(x,y) = \frac{x^2y}{x^4 + y^2}$ at the origin, along $y = mx$ the value is $\frac{mx^3}{x^4 + m^2x^2} = \frac{mx}{x^2 + m^2} \to 0$, but along the parabola $y = x^2$ it is $\frac{x^4}{2x^4} = \frac12$. Two curves through the origin give different limits, so no limit exists.
