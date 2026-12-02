# Laplace Equation

**Laplace equation:** $\Delta u = u_{xx} + u_{yy} = 0$. Solutions are **harmonic**: they satisfy the mean value property, take their maxima on the boundary, and solve the Dirichlet problem (prescribed boundary values, harmonic inside).

## Worked: checking u = xy is harmonic

Test $u(x, y) = xy$:
1. Differentiate in $x$ twice: $u_x = y$, so $u_{xx} = 0$.
2. Differentiate in $y$ twice: $u_y = x$, so $u_{yy} = 0$.
3. Add: $\Delta u = 0 + 0 = 0$.

So $xy$ is harmonic, while $x^2 + y^2$ is not, since $\Delta(x^2+y^2) = 2 + 2 = 4$.

## Worked: the center equals the average

Take the harmonic $u(x, y) = x^2 - y^2$ on the disk of radius 2:
1. Average $u$ over the circle: opposite points $(\pm a, \pm b)$ cancel, so the average is 0.
2. The mean value property says $u$ at the center equals that average: $u(0, 0) = 0$.
3. Check directly: $0^2 - 0^2 = 0$.

So interior values are forced by surrounding values, harmonic functions cannot freelance.

## Maxima live on the boundary

A non-constant harmonic function never attains its maximum (or minimum) inside the domain, both sit on the boundary. That is the maximum principle, and it makes the Dirichlet problem well-posed: boundary data $f$ extends inward to exactly one harmonic $u$.

## Theorem (separation in a rectangle)

The harmonic functions on $(0,a)\times(0,b)$ vanishing on three sides take the form $u=\sum_n b_n\sin\frac{n\pi x}{a}\sinh\frac{n\pi y}{a}$, and the remaining boundary data determine $b_n$ by orthogonality of the sines.

## Proof

Writing $u=X(x)Y(y)$ in $u_{xx}+u_{yy}=0$ gives $X''/X=-Y''/Y=\lambda$, constant. The vanishing on $x=0,a$ forces $\lambda=(n\pi/a)^2$ with $X=\sin(n\pi x/a)$, and then $Y=\sinh(n\pi y/a)$ is the solution vanishing at $y=0$ (the other solution $\cosh$ would not vanish there). The coefficients follow from expanding the boundary datum in the sine basis, and the series converges because $\sinh$ grows exponentially while the coefficients decay.

## Worked example

On the unit square with $u=0$ on three sides and $u(x,1)=\sin\pi x$.

**Step 1.** Only the $n=1$ term can be present, since the data already are a single sine.

**Step 2.** Then $u=b_1\sin\pi x\sinh\pi y$ with $b_1\sinh\pi=1$.

**Step 3.** Hence $b_1=1/\sinh\pi=1/11.5487=0.08659$.

**Answer.** $u=\dfrac{\sin\pi x\,\sinh\pi y}{\sinh\pi}$.

**Check.** $u(x,1)=\sin\pi x$ by construction, $u(x,0)=0$, and $\Delta u=(-\pi^2+\pi^2)u=0$.

### Common mistake

Using $\sinh$ in $x$ and $\sin$ in $y$, which swaps the roles and generally violates the boundary conditions that were imposed first.
