# Line integrals

## Integrating along a path

A line integral adds up a quantity along a curve rather than across an interval. Writing the path as \(x(t), y(t)\) over \(a \le t \le b\), the integral of a field \((P, Q)\) is

\[\int_C P\,dx + Q\,dy = \int_a^b \left(P\,\frac{dx}{dt} + Q\,\frac{dy}{dt}\right) dt.\]

The path's direction matters: reversing the parameter interval changes the sign.

## Gradient fields

When \((P, Q)\) is the gradient of a function \(f\), the integral is \(f\) evaluated at the endpoint minus its value at the start. For \((x, y)\), which is the gradient of \((x^2 + y^2)/2\), the integral from the origin to \((4, 6)\) is \((16 + 36)/2 = 26\).

The path never enters the calculation, which is the whole content of the fundamental theorem for line integrals.

## Path independence

A field is a gradient exactly when it is path independent, and by Clairaut that happens when \(\partial P/\partial y = \partial Q/\partial x\). When the test fails, a closed loop can return a non-zero value, and that number is what a curl measures.

## Theorem (line integrals are parametrisation invariant)

Let $F$ be continuous on a piecewise smooth curve $C$ and let $\gamma$ be any piecewise smooth parametrisation of $C$ traversing it once in the chosen direction. Then $\int_C F\cdot dr=\int_a^b F(\gamma(t))\cdot\gamma'(t)\,dt$ does not depend on the choice of $\gamma$.

## Proof

Let $\gamma_1:[a_1,b_1]\to C$ and $\gamma_2:[a_2,b_2]\to C$ traverse $C$ once in the same direction and define $h=\gamma_2^{-1}\circ\gamma_1$, a strictly increasing $C^1$ reparametrisation. Substituting $t=h(s)$ in the first integral gives $\int F(\gamma_1(h(s)))\cdot\gamma_1'(h(s))h'(s)\,ds=\int F(\gamma_2(s))\cdot\gamma_2'(s)\,ds$ by the chain rule, which is the second integral.

## Worked example

Compute $\int_C F\cdot dr$ for $F=(x,y)$ along the parabola $y=x^2$ from $(0,0)$ to $(1,1)$.

**Step 1.** Parametrise $r(t)=(t,t^2)$, so $r'(t)=(1,2t)$.

**Step 2.** $F(r(t))=(t,t^2)$, hence $F\cdot r'=t+2t^3$.

**Step 3.** Integrate: $\int_0^1(t+2t^3)dt=\frac12+\frac12=1$.

**Step 4.** Compare with the potential $f=\frac12(x^2+y^2)$: $f(1,1)-f(0,0)=1$.

**Answer.** The integral is $1$, the same as along the straight segment.

**Check.** Agreement confirms path independence on this simply connected region.

### Common mistake

Forgetting the factor $|r'(t)|$ in a *scalar* line integral $\int_C f\,ds$. The vector integral uses $r'\,dt$, not $|r'|\,dt$.
