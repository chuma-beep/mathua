# Simpson's Rule

**Simpson's rule:** fit a parabola through the two endpoints and the midpoint, integrate it exactly, and weight the endpoints once and the midpoint four times.

## Fitting a parabola

A straight line cannot capture curvature, so Simpson's rule fits a parabola through three values and integrates it exactly. The resulting weights are one for each endpoint and four for the midpoint, all over six, times the width. The rule is exact for any polynomial up to degree three, even though the parabola is only degree two, because the cubic error term cancels by symmetry.

## Worked: the square over an interval

For the square function on the interval from nought to one, the endpoint values are nought and one and the midpoint value is a quarter. The weighted sum is nought plus four times a quarter plus one, which is two, over six, giving one third. That is the exact integral, because the square is below degree three.

## Why it is the default

Simpson's rule is exact for cubics and has an error proportional to the fourth power of the width times the fourth derivative. That is two orders better than the trapezoid rule for the same number of samples, at almost no extra cost. It is the standard rule whenever the integrand is smooth and the sample points can be chosen.

## Theorem (Simpson's rule is fourth order)

For three equally spaced points with $h=(b-a)/2$,
$$\int_a^bf\approx\frac h3\bigl(f(a)+4f(c)+f(b)\bigr),\qquad\text{error}=-\frac{h^5}{90}f^{(4)}(\xi).$$

## Proof

Fit the quadratic through the three points and integrate it exactly. The quadratic's integral equals the stated combination, since the Lagrange weights integrate to $h/3$, $4h/3$, $h/3$. The error term follows from the Hermite-type remainder for the quadratic interpolant after an integration by parts, or by applying the Peano kernel theorem with the kernel $(t-a)(t-c)(t-b)$ integrated, which gives the constant $1/90$.

## Worked example

**Step 1.** Approximate $\int_0^1e^x\,dx$ with $h=0.5$ and the points $0,0.5,1$.
**Step 2.** $S=\frac{0.5}{3}(1+4\cdot1.64872+2.71828)=\frac{0.5}{3}(10.31317)$.
**Step 3.** $S=1.71886$, against $1.71828$.

**Answer.** $S=1.71886$, error $5.8\times10^{-4}$.

**Check.** The trapezoid with the same points erred by $3.6\times10^{-2}$, about 60 times more, consistent with two extra orders.

### Common mistake

applying the rule to an odd number of subintervals; Simpson needs an even count, otherwise the last interval has no partner.
