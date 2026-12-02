# Work as a line integral

## Force along a path

The work a field does on an object moving along a path is the line integral of the field along it:

\[W = \int_C \mathbf{F} \cdot d\mathbf{r}.\]

Only the component of the force along the direction of travel contributes, which is why the integrand is a dot product rather than a magnitude.

## A constant force

For a constant force \((3, 4)\) moving an object from the origin to \((2, 5)\), the work is \(3 \times 2 + 4 \times 5 = 26\). Along a straight displacement the integral of a constant field is just the dot product of the force with that displacement.

For a force that varies, the integral has to be evaluated, and the path matters: the same start and end points can give different work when the field is not a gradient.

## Conservative forces

When the field is a gradient the work depends only on the endpoints, which is the content of the potential. Gravity and electrostatic force are of that kind, and the work around a closed loop is then zero.

That is also why a potential is worth finding: the work it reports is the same along every path, so the path can be chosen freely and the calculation reduced to two evaluations.

## Theorem (work is the line integral of force)

For a force field $F$ along a path $\gamma:[a,b]\to\mathbb{R}^3$ the work done is $W=\int_a^b F(\gamma(t))\cdot\gamma'(t)\,dt$. If $F=\nabla f$ then $W=f(\gamma(b))-f(\gamma(a))$; if $F$ has nonzero curl somewhere enclosed by the path, the work can depend on the path.

## Proof

The work along a short segment is the component of force along the displacement, $F\cdot\Delta r$, and the integral is the limit of the sum over a partition. When $F=\nabla f$, the chain rule gives $\frac{d}{dt}f(\gamma(t))=\nabla f\cdot\gamma'$, so the integral is the total derivative and the fundamental theorem of calculus gives the endpoint difference.

## Worked example

Let $F=(y,x)$ and $\gamma$ the straight segment from $(0,0)$ to $(1,1)$.

**Step 1.** Parametrise $\gamma(t)=(t,t)$, $0\le t\le1$, so $\gamma'=(1,1)$.

**Step 2.** $F(\gamma(t))=(t,t)$, hence $F\cdot\gamma'=2t$.

**Step 3.** $W=\int_0^1 2t\,dt=1$.

**Step 4.** Check by the potential: $f=xy$, and $f(1,1)-f(0,0)=1$.

**Answer.** $W=1$.

**Check.** The same value is obtained along the parabola $y=x^2$, because the field is conservative.

### Common mistake

Integrating $|F|$ along the path instead of the tangential component $F\cdot\gamma'$. Against a perpendicular displacement the work is zero even though $|F|$ is positive.
