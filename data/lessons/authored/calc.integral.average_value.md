# The average value of a function

## Dividing by the width

The average value of a continuous function on an interval is its integral divided by the interval's width:

\[
f_{\text{avg}} = \frac{1}{b-a}\int_a^b f(x)\,dx.
\]

For a linear function on an interval starting at zero, that is the value at the interval's midpoint, which is a useful check on the formula.

## What average means here

The integral is the area under the curve, and dividing by the width turns area into a height: the average value is the height of the rectangle that has the same base and the same area as the region under the curve. Nothing about the function's shape survives, only its average.

That reading explains why the average of a linear function is its midpoint value and why the average of a constant is the constant itself.

## Using it

The theorem that makes the average value useful is that a continuous function actually takes it somewhere on the interval. So an average speed is a speed that was attained, and an average temperature is a temperature that occurred.

That is the mean value theorem for integrals, and it is why an average value is a fact about the function rather than only about its integral.

## Theorem (mean value theorem for integrals)

If $f$ is continuous on $[a,b]$, there is a point $c\in[a,b]$ with
$$ f(c)=\frac1{b-a}\int_a^b f(x)\,dx . $$

## Proof

Let $m$ and $M$ be the minimum and maximum of $f$ on $[a,b]$, which exist by
the extreme value theorem. Integrating $m\le f\le M$ over $[a,b]$ gives
$$ m(b-a)\le\int_a^b f\le M(b-a),\qquad\text{so}\qquad
   m\le\frac1{b-a}\int_a^b f\le M . $$
The average $A$ lies between two values attained by $f$, so the intermediate
value theorem (applied to the continuous $f$) produces $c$ with
$f(c)=A$.

## Worked example

Find the average of $f(x)=x^2$ on $[0,3]$ and a point where it is attained.

**Step 1.** Compute the integral: $\int_0^3x^2dx=\big[x^3/3\big]_0^3=9$.

**Step 2.** Divide by the length: $A=9/3=3$.

**Step 3.** Solve $f(c)=3$: $c^2=3$, so $c=\sqrt3\approx1.7320$.

**Answer.** The average value is $3$, attained at $c=\sqrt3$.

**Check.** $\sqrt3\approx1.732$ lies in $[0,3]$, and $f(\sqrt3)=3$ by
construction. Also $3$ lies between $f(0)=0$ and $f(3)=9$, as the proof
requires.

### Common mistake

Dividing by the wrong length, for instance computing $9/1$ or $9/2$, or
reporting the average as the point where $f$ is largest. A second slip is
assuming $c$ is always the midpoint: for $f=x^2$ on $[0,3]$ the midpoint
$1.5$ gives $2.25\neq3$.
