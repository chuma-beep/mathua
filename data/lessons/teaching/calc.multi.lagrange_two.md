# Lagrange Multipliers with Two Constraints

**Two constraints:** one multiplier is introduced per constraint, so the gradient of the objective lies in the plane spanned by the two constraint gradients at an extremum.

## The system of equations

To extremise a function subject to two constraints, the gradient of the objective is set equal to one multiple of the first constraint gradient plus another multiple of the second. Along with the two constraint equations themselves, this gives as many equations as unknowns: the coordinates and the two multipliers. The geometric meaning is that the objective's gradient lies in the plane spanned by the two constraint gradients, so no small step that keeps both constraints satisfied can increase the objective.

## The geometry of two constraints

Two smooth constraints cut out a curve, and a small motion along that curve is tangent to both constraint surfaces, so it is perpendicular to both constraint gradients. At an extremum the directional derivative of the objective along every such tangent must vanish, which holds exactly when the objective's gradient is a combination of the two constraint gradients. If the two constraint gradients are parallel, the constraints are degenerate at that point and the method must be applied on a smaller set; this is the analogue of a vanishing derivative in the one-constraint case.

## Solving and checking

Solving the system usually means eliminating the multipliers first and then the constraints, or using the multipliers to express coordinates in terms of them. Every solution of the system is a candidate, and the extrema are found among the candidates, including any points where the constraint gradients are degenerate. When the constrained set is compact the objective attains its extrema, so the candidate list is finite and the comparison is direct, exactly as in unconstrained optimisation.

## Theorem (Lagrange multipliers, two constraints)

If $f$ has a local extremum at $p$ on the set where $g=c$ and $h=d$, and $\nabla g(p)$ and $\nabla h(p)$ are linearly independent, then there exist $\lambda,\mu$ with
$$\nabla f(p)=\lambda\nabla g(p)+\mu\nabla h(p).$$

## Proof

Two independent normals cut out a surface whose tangent plane at $p$ is the common orthogonal complement, of dimension one. Any curve $\gamma$ in the constraint set through $p$ has $\nabla f(p)\cdot\gamma'(0)=0$, so $\nabla f(p)$ is orthogonal to that tangent line, hence lies in the two-dimensional span of $\nabla g(p)$ and $\nabla h(p)$.

## Worked example

Maximise $f(x,y,z)=xyz$ subject to $x+y+z=9$ and $x=y$.

**Step 1.** $\nabla f=(yz,xz,xy)$, $\nabla g=(1,1,1)$, $\nabla h=(1,-1,0)$.

**Step 2.** The equations are $yz=\lambda+\mu$, $xz=\lambda-\mu$, $xy=\lambda$.

**Step 3.** Subtracting the first two gives $z(y-x)=2\mu$, and with $x=y$ this forces $\mu=0$, so $\lambda=xy=x^2$ and $z=x$ from the first equation.

**Step 4.** The first constraint gives $3x=9$, so $x=y=z=3$ and $f=27$.

**Answer.** Maximum $27$ at $(3,3,3)$.

**Check.** Substituting $y=x$ and $z=9-2x$ reduces the problem to $x^2(9-2x)$, whose derivative $18x-6x^2=6x(3-x)$ vanishes at $x=3$ and changes from positive to negative there.

### Common mistake

Applying a single multiplier when two constraints are active. Writing only $\nabla f=\lambda\nabla g$ here would force $yz=xz=xy=\lambda$, giving $x=y=z$, which happens to be right only because the second constraint is consistent with that point; in general the multiplier $\mu$ is needed for each independent constraint.
