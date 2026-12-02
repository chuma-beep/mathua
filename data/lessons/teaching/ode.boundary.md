# Boundary Value Problems

**BVP:** an ODE $y'' = f(x, y, y')$ with conditions pinned at two points, $y(a) = \alpha$ and $y(b) = \beta$, unlike an IVP, which prescribes $y$ and $y'$ at one point. A BVP may have no solution, one, or infinitely many.

## Worked: pinning down y'' = 0

Solve $y'' = 0$ with $y(0) = 0$ and $y(1) = 3$:
1. Integrate twice: $y' = C$, then $y = Cx + D$.
2. Apply $y(0) = 0$: $D = 0$, so $y = Cx$.
3. Apply $y(1) = 3$: $C = 3$, so $y = 3x$.

So this BVP has exactly one solution, $y = 3x$, the straight line through the two pinned points.

## Worked: same ODE, different pins

Keep $y'' = 0$ but change the pins to $y(0) = 1$ and $y(1) = 1$:
1. Again $y = Cx + D$ from two integrations.
2. Now $y(0) = 1$ gives $D = 1$, so $y = Cx + 1$.
3. Then $y(1) = 1$ gives $C + 1 = 1$, so $C = 0$ and $y = 1$.

So the constant function $y = 1$ is the unique solution, the pins alone select it from the whole family $Cx + D$.

## IVP always answers, BVP sometimes

Picard guarantees an IVP has exactly one local solution, but a BVP can have zero, one, or infinitely many, resonance ($y'' + \pi^2 y = 0$ with $y(0) = y(1) = 0$) admits a whole line of solutions. The shooting method turns a BVP into repeated IVPs that home in on the far pin, while Green's functions and the Fredholm alternative state exactly when a solution exists.

## Theorem (uniqueness for two-point problems)

For $y''+Py'+Qy=0$ with boundary conditions $\alpha_1y(a)+\beta_1y'(a)=0$, $\alpha_2y(b)+\beta_2y'(b)=0$, either the only solution is $y\equiv0$ and the inhomogeneous problem has a unique solution for every right-hand side, or the homogeneous problem has a nontrivial solution and the inhomogeneous one is solvable only when the data satisfy an orthogonality condition.

## Proof

The solution space is two-dimensional; the two boundary conditions are two linear equations in the two constants. The determinant is nonzero exactly when only the zero solution satisfies both, in which case the linear system is invertible and any forcing is matched uniquely. When the determinant vanishes, the homogeneous problem has a one-parameter family and the inhomogeneous system is consistent only for data orthogonal to that family, by the Fredholm alternative.

## Worked example

Solve $y''+y=0$, $y(0)=0$, $y(\pi/2)=1$.

**Step 1.** $y=C_1\cos x+C_2\sin x$; $y(0)=C_1=0$.

**Step 2.** $y(\pi/2)=C_2=1$.

**Answer.** $y=\sin x$, unique.

**Check.** $y''=-y$, $y(0)=0$, $y(\pi/2)=1$.

Compare $y(0)=0$, $y(\pi)=0$: then $C_2\sin\pi=0$ for every $C_2$, so the solution $C_2\sin x$ is not unique, and $y''+y=1$ with those data is unsolvable because $\int_0^\pi 1\cdot\sin x\,dx=2\neq0$.

### Common mistake

Assuming every boundary value problem has a unique solution. The interval length relative to the natural frequency decides it, and at a resonant length the data must be compatible.
