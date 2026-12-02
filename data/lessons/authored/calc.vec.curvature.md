# Curvature

## The formula

Curvature measures how sharply a curve turns and does not depend on how fast it is traced. For a graph \(y = f(x)\),

\[\kappa = \frac{|y''|}{\left(1 + (y')^2\right)^{3/2}}.\]

The second derivative supplies the turning and the denominator converts a change in slope into a change in direction: a steep slope needs a larger second derivative to turn through the same angle.

## A parabola at its vertex

For \(y = ax^2\) the vertex is at \(x = 0\), where \(y' = 0\) and \(y'' = 2a\). The denominator is 1 and the curvature is \(2a\): the larger the coefficient, the more sharply the parabola bends at its vertex.

Away from the vertex the slope term grows, so the same parabola is less curved there even though its second derivative is unchanged.

## Circles

A circle of radius \(r\) has curvature \(1/r\) at every point, which is the case that names the quantity: curvature is the reciprocal of the radius of the circle that best fits the curve there. A straight line has zero curvature, and a large circle has almost none.

That reciprocal relationship is what makes curvature the right measure for a curve that is traced at varying speed, and it is why the parametrised form of the formula divides by the cube of the speed.

## Theorem (curvature of a space curve)

For a regular curve $r(t)$ the curvature is
$$\kappa = \frac{|r'(t) \times r''(t)|}{|r'(t)|^{3}}.$$
It is independent of the parametrisation and measures the rate at which the unit tangent turns per unit arc length.

## Proof

Let $s$ be arc length and $T = dr/ds$ the unit tangent. Then $\kappa = |dT/ds|$. The chain rule gives $dT/ds = (dT/dt)/(ds/dt) = (dT/dt)/|r'|$. Since $T = r'/|r'|$ is a unit vector, $T \cdot T' = 0$, so $T'$ is perpendicular to $T$ and $|T \times T'| = |T'|$. Differentiating $r' = |r'|T$ gives $r'' = (d|r'|/dt)T + |r'|T'$, so $r' \times r'' = |r'|^2 (T \times T')$. Taking lengths, $|r' \times r''| = |r'|^2|T'|$, hence $|T'| = |r' \times r''|/|r'|^2$ and $\kappa = |T'|/|r'| = |r' \times r''|/|r'|^3$.

## Worked example

Find the curvature of $r(t) = (t,\ t^2,\ 0)$ at $t = 1$.

**Step 1.** $r'(t) = (1,\ 2t,\ 0)$ and $r''(t) = (0,\ 2,\ 0)$.

**Step 2.** The cross product is
$$r' \times r'' = \begin{vmatrix} i & j & k \\ 1 & 2t & 0 \\ 0 & 2 & 0 \end{vmatrix} = (0,\ 0,\ 2).$$

**Step 3.** $|r' \times r''| = 2$ and $|r'(1)| = \sqrt{1 + 4} = \sqrt5$, so $|r'|^3 = 5\sqrt5$.

**Step 4.** $\kappa = 2/(5\sqrt5) \approx 0.1789$.

**Answer.** $\kappa = \frac{2}{5\sqrt5}$.

**Check.** The parabola $y = x^2$ has curvature $|y''|/(1 + y'^2)^{3/2} = 2/(1 + 4x^2)^{3/2}$; at $x = 1$ this is $2/5^{3/2}$, identical. As $|x| \to \infty$ the parabola flattens and $\kappa \to 0$, which the formula reflects.

### Common mistake

Using $|r''|$ alone. A particle moving fast along a straight line has large $|r''|$ if its speed changes, yet the line has zero curvature; the cross product removes the tangential acceleration and keeps only the turning part.
