# Arc length of a parametrised curve

## The speed integral

Moving along a parametrised curve, the distance covered in a short time is the speed times the time, so the length of the path is the integral of the speed:

\[L = \int_a^b \sqrt{\left(\frac{dx}{dt}\right)^2 + \left(\frac{dy}{dt}\right)^2}\,dt.\]

The integrand is the length of the velocity vector, which is why the formula holds for any parametrisation of the same path: reparametrising changes the speed and the interval together, and the two cancel.

## Straight parametrisations

For \(x = 3t\) and \(y = 4t\) with \(0 \le t \le 1\), the velocity is constant and its length is \(\sqrt{9 + 16} = 5\). The integral of a constant over an interval of length 1 is that constant, so the arc length is 5, which agrees with the distance between the endpoints.

A direction whose two legs form a right triangle with a whole hypotenuse therefore gives a whole length, and that is the easiest place to check the formula by hand.

## Why the formula works

The curve is approximated by short straight pieces. Each piece has length about \(\sqrt{(\Delta x)^2 + (\Delta y)^2}\), dividing by \(\Delta t\) and multiplying by it again turns the sum into a Riemann sum for the speed, and the integral is the limit.

The same reasoning gives the arc length of a graph, \(\int \sqrt{1 + (y')^2}\,dx\), by choosing \(x\) itself as the parameter.

## Theorem (arc length of a parametric curve)

If $r : [a,b] \to \mathbb{R}^3$ is continuously differentiable and regular ($r'(t) \neq 0$), its arc length is
$$L = \int_a^b |r'(t)|\,dt.$$

## Proof

Partition $[a,b]$ into $a = t_0 < t_1 < \cdots < t_n = b$. The polygonal length $\sum |r(t_i) - r(t_{i-1})|$ tends to the integral as the mesh shrinks, because on each subinterval the mean value theorem gives $r(t_i) - r(t_{i-1}) = r'(c_i)(t_i - t_{i-1})$ componentwise, so each chord length is $|r'(c_i)|\Delta t_i$ up to an error that vanishes uniformly; the resulting Riemann sums converge to $\int |r'|$.

## Worked example

Find the length of one turn of the helix $r(t) = (\cos t,\ \sin t,\ t)$ for $0 \le t \le 2\pi$.

**Step 1.** $r'(t) = (-\sin t,\ \cos t,\ 1)$.

**Step 2.** $|r'(t)| = \sqrt{\sin^2 t + \cos^2 t + 1} = \sqrt{2}$, a constant, so the helix is traversed at constant speed.

**Step 3.** $L = \int_0^{2\pi} \sqrt{2}\,dt = 2\sqrt{2}\,\pi \approx 8.8858$.

**Answer.** $L = 2\pi\sqrt{2}$.

**Check.** Unroll the cylinder: one turn becomes a straight segment with horizontal distance $2\pi$ (the circumference) and vertical rise $2\pi$, so its length is $\sqrt{(2\pi)^2 + (2\pi)^2} = 2\pi\sqrt2$. The integral agrees.

### Common mistake

Integrating $|r(t)|$ instead of $|r'(t)|$. The first is the distance from the origin, which has nothing to do with how far the curve travels.
