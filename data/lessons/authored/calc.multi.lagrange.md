# Lagrange multipliers

## Gradients in line

At an extremum of \(f\) subject to a constraint \(g = c\), the two gradients are parallel:

\[\nabla f = \lambda \nabla g.\]

If they were not, a small move along the constraint curve would still change \(f\), so the point would not be an extremum. The constant \(\lambda\) is the multiplier, and it measures how much the optimum would improve if the constraint were relaxed.

## The method

Write the two partial equations together with the constraint and solve. Maximising \(xy\) subject to \(x + y = 10\) gives \(y = \lambda\), \(x = \lambda\) and so \(x = y = 5\), with a maximum value of 25.

Three equations in three unknowns is the usual shape, and the constraint is one of them: it is not solved and substituted, it is carried along.

## Why the tangency condition

The constraint curve is a level set of \(g\), so its tangent is perpendicular to \(\nabla g\). The level sets of \(f\) are perpendicular to \(\nabla f\). An extremum along the curve is a point where the curve touches a level set of \(f\) rather than crossing it, so the two normals point the same way, which is the parallel condition again.

That geometric picture also explains the failure modes: a corner of the constraint, or a point where \(\nabla g\) vanishes, needs to be checked separately because the tangent is not defined there.

## Theorem (Lagrange multipliers, one constraint)

Let $f$ and $g$ be continuously differentiable and suppose $f$ restricted to the level set $g=c$ has a local extremum at $p$, where $\nabla g(p)\neq0$. Then there is a real $\lambda$ with
$$\nabla f(p)=\lambda\nabla g(p).$$

## Proof

Because $\nabla g(p)\neq0$, the level set is locally a smooth curve, say $\gamma$ with $\gamma(0)=p$ and $\gamma'(0)\neq0$ spanning its tangent line. The function $t\mapsto f(\gamma(t))$ has a local extremum at $t=0$, so its derivative vanishes: $\nabla f(p)\cdot\gamma'(0)=0$. Thus $\nabla f(p)$ is orthogonal to the tangent line, and in the plane the orthogonal complement of a line is one-dimensional, spanned by $\nabla g(p)$, which is also orthogonal to the tangent by the level-curve theorem. Hence $\nabla f(p)$ is a scalar multiple of $\nabla g(p)$.

## Worked example

Maximise $f(x,y)=xy$ subject to $x+y=10$, $x,y>0$.

**Step 1.** $g=x+y-10$, so $\nabla g=(1,1)$ and $\nabla f=(y,x)$.

**Step 2.** The multiplier equations are $y=\lambda$ and $x=\lambda$, hence $x=y$.

**Step 3.** The constraint then gives $x=y=5$, with $f=25$.

**Answer.** The maximum is $25$ at $(5,5)$.

**Check.** Write $y=10-x$; then $f=x(10-x)=25-(x-5)^2\le25$, with equality only at $x=5$.

### Common mistake

Solving $\nabla f=0$ and then checking the constraint. Here $\nabla f=(y,x)$ vanishes at the origin, which is not on the constraint at all; the multiplier condition is what couples the two.
