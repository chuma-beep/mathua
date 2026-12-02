# The Dirichlet problem

The Dirichlet problem asks for a harmonic function with prescribed boundary values. On a disk it has a unique solution for continuous boundary data.

## Boundary data

The boundary values are given on the circle. The solution is harmonic inside and continuous up to the boundary. Constant boundary data produces the same constant inside.

## An interior point

The value at an interior point is determined by the boundary data. For constant data it is that constant. For nonconstant data it is a weighted average of the boundary values.

## Uniqueness

If two harmonic functions have the same boundary data, their difference is harmonic and zero on the boundary. The maximum principle forces the difference to be zero. The solution is unique.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Dirichlet problem on the disc: existence and uniqueness)

For continuous boundary data $f$ on the unit circle there is exactly one harmonic function $u$ on the open unit disc with $u \to f$ at the boundary.

## Proof

Existence is the Poisson integral formula: $u$ defined by the Poisson kernel is harmonic and has the right boundary limit. For uniqueness, let $u_1, u_2$ be two solutions and set $w = u_1 - u_2$. Then $w$ is harmonic and tends to $0$ at every boundary point, so for $\epsilon > 0$ the function $w - \epsilon$ has no interior maximum by the maximum principle; letting $\epsilon \to 0$ gives $w \le 0$, and the same argument with $-w$ gives $w \ge 0$. Hence $w = 0$. $\square$

## Worked example

Solve $\Delta u = 0$ in the unit disc with $u(1,\theta) = 3 + 2\cos\theta$.

**Step 1.** Read the boundary data as a Fourier series: the constant term is $3$ and the first harmonic coefficient is $2$.

**Step 2.** Extend each term harmonically: a constant stays constant, and $\cos\theta$ extends to $r\cos\theta = x$. So $u = 3 + 2x$.

**Step 3.** Check the boundary: at $r = 1$, $u = 3 + 2\cos\theta$, which is the data.

**Step 4.** Check harmonicity: $\Delta(3 + 2x) = 0$.

**Answer.** $u(x,y) = 3 + 2x$; in particular $u(0,0) = 3$ and $u(1,0) = 5$.

**Check.** The mean value property requires $u(0,0)$ to equal the average of the data, and $\frac{1}{2\pi}\int_0^{2\pi}(3 + 2\cos\theta)\,d\theta = 3$, which agrees.

### Common mistake

Data that is only piecewise continuous still has a solution in the disc, but the boundary is approached only at continuity points. Demand continuity only where the data has it, and do not claim interior values equal the data at a jump.
