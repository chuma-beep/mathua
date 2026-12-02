# The Trapezoid Rule

**Trapezoid rule:** estimate the integral over one interval by the area of the trapezoid under the straight line joining the two endpoint values.

## Replacing the curve by a chord

The integral is the area under the curve. The trapezoid rule replaces the curve on the interval by the chord joining its endpoints and takes the area of the resulting trapezoid, which is the width times the average of the two endpoint values. It is exact for straight lines and is the simplest of all quadrature rules.

## Worked: the square over an interval

For the square function on the interval from nought to one, the endpoint values are nought and one, so the estimate is one half of their sum, which is 0.5. Over the interval from one to two the endpoint values are one and four, so the estimate is three halves of their sum, which is 2.5. The exact integrals are one third and seven thirds, so the rule overestimates a convex function.

## When it is exact and when it is not

The trapezoid rule is exact whenever the function is a straight line, so its error comes from the curvature. For a convex function it overestimates, and for a concave function it underestimates, because the chord lies on one side of the curve. The error is proportional to the cube of the width times the second derivative, which is why the rule improves quickly as the interval shrinks.

## Theorem (the trapezoid rule is second order)

For $f\in C^2$ on $[a,b]$ with $h=b-a$,
$$\int_a^bf\approx\frac h2\bigl(f(a)+f(b)\bigr),\qquad \text{error}=-\frac{h^3}{12}f''(\xi).$$

## Proof

The rule is the integral of the linear interpolant. The interpolation error on $[a,b]$ is $\frac{f''(\xi_t)}{2}(t-a)(t-b)$, and integrating that factor gives $\int_a^b(t-a)(t-b)\,dt=-\frac{h^3}{6}$; applying the mean value theorem for integrals to the continuous factor $f''$ yields the stated form.

## Worked example

**Step 1.** Approximate $\int_0^1e^x\,dx$ with $h=1$.
**Step 2.** $T=\frac12(1+e)=0.5\cdot3.71828=1.85914$.
**Step 3.** The exact value is $e-1=1.71828$, so the error is $0.14086$.

**Answer.** $T=1.85914$ against $1.71828$.

**Check.** The error formula predicts $-\frac{1}{12}e^{\xi}$ with $\xi\in(0,1)$, that is between $-0.2265$ and $-0.0833$; the observed $-0.1409$ lies inside.

### Common mistake

using the rule with $h$ as the number of subintervals rather than the width, which scales the answer by a factor of $n$.
