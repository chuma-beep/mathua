# The second-derivative test in two variables

## The discriminant

At a critical point of \(f(x,y)\) in two variables, the test uses

\[D = f_{xx}f_{yy} - \left(f_{xy}\right)^2.\]

The mixed derivative is squared and subtracted, which is what makes the test different from the one-variable case: a large \(f_{xy}\) can pull a point from a minimum into a saddle.

## Minima, maxima and saddles

With \(D > 0\) the point is a minimum when \(f_{xx} > 0\) and a maximum when \(f_{xx} < 0\). With \(D < 0\) it is a saddle, and with \(D = 0\) the test says nothing.

For \(f = 3x^2 + 4y^2\) at the origin, \(f_{xx} = 6\), \(f_{yy} = 8\) and \(f_{xy} = 0\), so \(D = 48\) and the point is a minimum. Changing the second coefficient to \(-4y^2\) makes \(D = -48\) and the same origin a saddle.

## Why the test fails when D is zero

The formula is the determinant of the matrix of second derivatives, so \(D = 0\) says that matrix is singular and the quadratic approximation has a flat direction. Higher-order terms then decide the shape, and no test built only from second derivatives can see them.

## Theorem (second-derivative test in two variables)

Let $a$ be a critical point of $f$ with continuous second partials, and put
$$D=f_{xx}(a)f_{yy}(a)-f_{xy}(a)^2 .$$
If $D>0$ and $f_{xx}(a)>0$ then $a$ is a local minimum; if $D>0$ and $f_{xx}(a)<0$ then a local maximum; if $D<0$ then $a$ is a saddle point; if $D=0$ the test is inconclusive.

## Proof

The Taylor expansion at a critical point is $f(a+h)=f(a)+\tfrac12h^{T}Hh+o(|h|^2)$. If $D>0$ the eigenvalues of $H$ have the same sign, equal to the sign of $f_{xx}$ because the determinant is their product and the trace their sum; a positive definite $H$ makes the quadratic term positive for every $h\neq0$, hence a minimum, and a negative definite one a maximum. If $D<0$ the eigenvalues have opposite signs, so along one eigenline the quadratic term is positive and along the other negative, which makes $a$ a saddle. When $D=0$ one eigenvalue vanishes and the quadratic term says nothing about higher-order behaviour.

## Worked example

Take $f(x,y)=x^2-y^2$.

**Step 1.** $\nabla f=(2x,-2y)=0$ only at the origin.

**Step 2.** $f_{xx}=2$, $f_{yy}=-2$, $f_{xy}=0$, so $D=-4<0$.

**Step 3.** Along $y=0$ the function is $x^2$, increasing away from $0$; along $x=0$ it is $-y^2$, decreasing.

**Answer.** The origin is a saddle point with value $0$, not an extremum.

**Check.** $f(0.1,0)=0.01>0$ and $f(0,0.1)=-0.01<0$, so every disc around the origin contains both larger and smaller values.

### Common mistake

Treating $D=0$ as "no extremum". For $f=x^4+y^4$ the origin has $D=0$ and is a strict minimum, while for $f=x^3$ it is not; the test is silent, and the function itself must be examined.
