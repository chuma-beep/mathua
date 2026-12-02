# Increasing and decreasing intervals

A function is increasing on an interval when larger inputs give larger outputs, and decreasing when larger inputs give smaller outputs. The intervals are read from the graph from left to right.

## Reading a graph

Follow the curve from left to right. Where it rises the function is increasing; where it falls it is decreasing.

## Turning points

A local maximum ends an increasing interval and begins a decreasing one. A local minimum does the reverse.

## Open intervals

Intervals of increase and decrease are written with open endpoints, because the turning point itself belongs to neither direction.

To check your understanding, move left to right, locate maxima and use open endpoints.

State intervals in input values, never in output values.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (monotonicity by the difference quotient)

On an interval, $f$ is increasing exactly when $\frac{f(b)-f(a)}{b-a} > 0$ for every pair $a<b$ in the interval, and decreasing when the ratio is negative.

## Proof

If $f$ is increasing then $a<b$ implies $f(a)<f(b)$, so the numerator and the denominator of the quotient have the same sign and the quotient is positive. Conversely, if every such quotient is positive, then $b-a>0$ forces $f(b)-f(a)>0$, which is the definition of increasing. The decreasing case is the same argument with the signs reversed.

## Worked example

Show that $f(x)=x^2-4x$ is increasing on $[2,\infty)$.

**Step 1.** Take $2 \le a < b$ and form the quotient.

**Step 2.** Compute $f(b)-f(a) = (b^2-a^2) - 4(b-a) = (b-a)(a+b-4)$.

**Step 3.** Divide by $b-a>0$: the quotient is $a+b-4$.

**Step 4.** Since $a \ge 2$ and $b > 2$, $a+b-4 > 0$, so the quotient is positive.

**Answer.** $f$ is increasing on $[2,\infty)$.

**Check.** The vertex is at $x=2$ and the parabola opens upward, so it rises to the right of the vertex; the algebra agrees with the graph.

### Common mistake

Testing two convenient points and concluding monotonicity. Two points only show one comparison; the quotient must be positive for every pair in the interval.
