# The Midpoint Rule

**Midpoint rule:** estimate the integral over one interval by the area of the rectangle whose height is the function value at the midpoint.

## Replacing the curve by a level

The midpoint rule samples the function once, at the centre of the interval, and treats that value as the height of the whole region. The estimate is the width times the value at the midpoint. It ignores the endpoints entirely, which is why it behaves differently from the trapezoid rule on curved functions.

## Worked: the square over an interval

For the square function on the interval from nought to one, the midpoint is one half and its square is a quarter, so the estimate is 0.25, which underestimates the exact value of one third. Over the interval from nought to two the midpoint is one and its square is one, so the estimate is two. The midpoint rule underestimates a convex function, the opposite of the trapezoid rule.

## A surprising accuracy

Although the midpoint rule uses only one sample, its error is proportional to the square of the width, the same order as the trapezoid rule, and its constant is about half as large. This is why it is often the better single-interval rule for smooth functions. The two rules bracket the answer from opposite sides when the function is convex or concave.

## Theorem (the midpoint rule has half the trapezoid error)

On $[a,b]$ with midpoint $c$,
$$\int_a^bf\approx hf(c),\qquad \text{error}=\frac{h^3}{24}f''(\xi),$$
so its error is half the trapezoid error with the opposite sign.

## Proof

Expand $f$ about $c$: $f(c+t)=f(c)+tf'(c)+\frac{t^2}{2}f''(c)+O(t^3)$. Integrating $t$ over $[-h/2,h/2]$ kills the linear term, leaving $hf(c)+\frac{h^3}{24}f''(c)$; replacing $f''(c)$ by its mean value over the interval gives the stated remainder.

## Worked example

**Step 1.** Approximate $\int_0^1e^x\,dx$ with two subintervals, $h=0.5$.
**Step 2.** $M=0.5(e^{0.25}+e^{0.75})=0.5(1.28403+2.11700)=1.70051$.
**Step 3.** The error is $-0.01777$, while the two-interval trapezoid gives $1.75393$, error $+0.03565$.

**Answer.** $M=1.70051$, error $-0.01777$.

**Check.** The ratio of the errors is exactly $-2$, as the two error formulas require, and the magnitudes fall by 4 when $h$ halves, confirming second order.

### Common mistake

assuming the midpoint rule is first order because it uses one point; the symmetry is what makes it second order.
