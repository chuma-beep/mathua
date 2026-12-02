# Cubic Splines

**Cubic spline:** a piecewise cubic polynomial that matches the data at the knots and matches its first and second derivatives across every knot, giving a smooth interpolant without high-degree oscillation.

## Pieces joined smoothly

Instead of one polynomial through all the points, a spline uses a cubic on each interval between knots. At each knot the two neighbouring cubics are made to agree in value and in their first and second derivatives, so the whole curve is twice differentiable. This smoothness is what makes splines look and behave well.

## Worked: the boundary conditions

The derivative matching gives enough equations for all the unknown coefficients except two, which the boundary conditions supply. The natural spline sets the second derivative to zero at the two endpoints, as if the curve were straight there. Other choices prescribe an endpoint slope, and all give a unique spline.

## Why splines beat one polynomial

A single high-degree interpolating polynomial can oscillate between the data, as Runge's phenomenon shows. Low-degree pieces cannot oscillate that way, and a cubic spline's error on each interval is proportional to the fourth power of the knot spacing times the fourth derivative. Splines are therefore the default tool for smooth interpolation and computer graphics.

## Theorem (the cubic spline is C2 and tridiagonal)

The natural cubic spline through $(x_i,y_i)$ is the piecewise cubic with continuous second derivative, zero second derivative at the ends, and it is the unique minimiser of $\int (g'')^2$ among interpolants with square-integrable second derivative.

## Proof

Writing $M_i=s''(x_i)$ and integrating the piecewise linear $s''$ twice gives the spline on each interval in terms of $M_{i-1},M_i$ and the values. Continuity of $s'$ at the interior nodes produces one linear equation per node, with coefficients $h_{i-1}/6$, $(h_{i-1}+h_i)/3$, $h_i/6$, which is symmetric positive definite and tridiagonal, so a unique solution exists. Optimality follows from the identity $\int(g'')^2=\int(s'')^2+\int(g''-s'')^2+2\int s''(g''-s'')$, where the cross term integrates by parts to zero because $s''$ is piecewise linear and the difference vanishes at the nodes and has zero derivative at the ends.

## Worked example

**Step 1.** Nodes $0,1,2$ with values $0,1,0$, natural ends ($M_0=M_2=0$).
**Step 2.** The single interior equation is $\frac16M_0+\frac23M_1+\frac16M_2=\frac{y_2-2y_1+y_0}{1}=-2$, so $M_1=-3$.
**Step 3.** On $[0,1]$, $s(x)=\frac{M_1}{6}((x-0)^3-(x-0))+\frac{y_1-y_0}{1}x$... substituting: $s(x)=-\frac12(x^3-x)+x=-\frac12x^3+\frac32x$.

**Answer.** $s(x)=-\frac12x^3+\frac32x$ on $[0,1]$ and $\frac12(x-2)^3-\frac32(x-2)$ on $[1,2]$.

**Check.** $s(1)=1$ from both pieces, $s'(1)=0$ from both, and $s''(1)=-3$ from both: the join is $C^2$.

### Common mistake

imposing $C^2$ but forgetting the end conditions, which leaves an underdetermined system and a spline that is not unique.
