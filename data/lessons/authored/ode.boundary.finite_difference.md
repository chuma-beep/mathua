# Finite-difference methods for boundary-value problems

Finite differences replace derivatives by differences on a grid. The boundary-value problem becomes a linear system.

## Build the grid equations

Divide the interval into N subintervals of width h. At each interior point replace y double prime by the centred second difference. The result is one linear equation per interior point.

## Insert the boundary values

The first and last grid values are known from the boundary conditions. Move those known terms to the right-hand side. The interior unknowns remain in a tridiagonal system.

## Solve the linear system

The tridiagonal system is solved by elimination or a specialised algorithm. The solution values approximate y at the grid points. The accuracy improves as h is reduced.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (second-order accuracy of the three-point scheme)

With $y_i\approx y(ih)$, $h=1/N$, the scheme
$$-\frac{y_{i+1}-2y_i+y_{i-1}}{h^2}=f(ih),\qquad y_0=y_N=0,$$
has a unique solution whose error is $O(h^2)$ as $h\to0$.

## Proof

Taylor's theorem gives $y(x+h)-2y(x)+y(x-h)=h^2y''(x)+\frac{h^4}{12}y^{(4)}(\xi)$, so the scheme is consistent to order $h^2$. The discrete matrix is symmetric positive definite (it is the Dirichlet form), hence invertible, and the discrete maximum principle bounds the inverse by $1/8$ uniformly, so the $O(h^2)$ consistency implies an $O(h^2)$ error bound.

## Worked example

Solve $-y''=2$ on $(0,1)$, $y(0)=y(1)=0$, with $h=1/4$.

**Step 1.** The exact solution is $y=x(1-x)$, so $y(0.5)=0.25$.

**Step 2.** The scheme gives the tridiagonal system with right side $2h^2=0.125$; symmetry suggests $y_1=y_3=a$, $y_2=b$.

**Step 3.** Then $-2a+b+0.125=0$ and $-2b+2a+0.125=0$, giving $a=0.1875$, $b=0.25$.

**Answer.** $y(0.25)=y(0.75)=0.1875$, $y(0.5)=0.25$, matching the exact values.

**Check.** $0.25(0.75)=0.1875$ exactly: for a quadratic solution the scheme is exact because the fourth derivative vanishes.

### Common mistake

Using $h=1$ or forgetting the $h^2$ factor on $f$, which scales the answer by $h^2$ and turns an accurate solution into a wrong one.
