# The catenary curve

A catenary is the curve a uniform chain takes when it hangs under its own weight, written \(y = a\cosh(x/a)\) with the lowest point at \(x = 0\).

## The hanging chain equation

The constant \(a\) is the tension at the lowest point divided by the weight per unit length, so it
sets the scale of the whole curve. For \(a = 2\) the equation is \(y = 2\cosh(x/2)\). At the
lowest point \(x = 0\) the height is two; at \(x = 2\) it is \(2\cosh 1 \approx 3.086\). A large
scale gives a flat chain, a small one falls away sharply.

## Height along the curve

The height grows symmetrically and almost quadratically near the bottom. At \(x = 4\) the height
is 7.524, which is 4.438 more than the height at \(x = 2\). The quadratic approximation
\(a + x^{2}/(2a)\) gives 3 at \(x = 2\), against the exact 3.086. That is close enough to explain
why a hanging chain can look like a parabola over a short span but far enough to matter over a
long one.

## Arc length of a catenary

The arc length from the lowest point is \(s = a\sinh(x/a)\), which grows faster than the
horizontal distance. For \(a = 2\) and \(x = 2\) the length is 2.350. Over the stretch from
\(x = 0\) to \(x = 4\) the length is \(2\sinh 2 \approx 7.254\), against a straight distance of
only four.

Height, slope and arc length all come from the same single scale \(a\).

## Theorem (The catenary)

A uniform chain hanging under its own weight takes the shape $y = a\cosh(x/a)$, and the arc length from the lowest point to $x$ is $a\sinh(x/a)$.

## Proof

Force balance on a segment from the lowest point gives a horizontal tension constant $T_0$ and a vertical component equal to the weight $\lambda g s$ of the arc, with $s$ the arc length. The slope satisfies $dy/dx = \lambda g s/T_0$, and differentiating with respect to $x$ using $ds/dx = \sqrt{1 + (dy/dx)^2}$ produces the differential equation $y'' = (1/a)\sqrt{1 + y'^2}$ with $a = T_0/(\lambda g)$. Its solution with minimum at the origin is the hyperbolic cosine.

## Worked example

A chain with $a = 10$ m spans a horizontal distance of $20$ m. Find the sag.

**Step 1.** At the ends $x = \pm10$, so $y = 10\cosh 1 \approx 15.431$ m.

**Step 2.** The lowest point is $y = 10$ m.

**Step 3.** The sag is $5.431$ m.

**Answer.** The chain sags about $5.43$ m.

**Check.** The arc length from the bottom to an end is $10\sinh 1 \approx 11.752$ m, longer than the horizontal half-span of $10$ m, as a hanging curve must be.

### Counterexample

A parabola is not a catenary, and the small-sag approximation is an approximation. For a $20$ m span with $5$ m sag the parabola and catenary differ by centimetres, but for a deep sag the difference is large and visible. Substituting the parabolic formula misstates the tension distribution, since the physics produces the hyperbolic cosine exactly.
