# Systems of Three Equations

**System of three equations:** three linear equations in three unknowns; it is solved by eliminating one unknown at a time until a single equation in one unknown remains.

## Elimination in three variables

The method is elimination repeated: combine two pairs of equations to remove the same variable, leaving a system of two equations in two unknowns, then solve that and back-substitute. The choice of which variable to remove first is free, and it is worth choosing the one that produces the simplest coefficients. Each step is the two-variable elimination already known, applied carefully to keep the equations paired.

## Back-substitution

Once one unknown is known, its value is substituted into the earlier two-variable equations to find a second, and both go back into an original equation to find the third. Working backwards through the equations is why the method is called back-substitution. Checking the solution in all three original equations catches any arithmetic slip, since a correct triple satisfies every one of them.

## What the solution means

A triple that satisfies all three equations is a point common to three planes in space, and the geometry mirrors the cases of two dimensions: the planes may meet in a single point, along a line, or not at all. One solution means one common point, infinitely many mean a common line or plane, and none mean the planes are arranged so that no point lies on all three. The algebra and the picture agree at every step.

## Theorem (systems in three variables)

A system of three linear equations in three unknowns has a unique solution exactly when its coefficient matrix is invertible, that is when the determinant is nonzero; otherwise it has none or infinitely many solutions.

## Proof

The system is $A\mathbf x=\mathbf b$. If $\det A\neq0$ then $A$ is invertible and $\mathbf x=A^{-1}\mathbf b$ is the unique solution. If $\det A=0$ the columns are dependent, so the image is a proper subspace and either $\mathbf b$ lies outside it (no solution) or inside it (a whole affine set of solutions).

## Worked example

Solve $x+y+z=6$, $2x-y+z=3$, $x+2y-z=3$.

**Step 1.** Subtract the first from the third: $y-2z=-3$.

**Step 2.** Subtract twice the first from the second: $-3y-z=-9$, so $z=9-3y$.

**Step 3.** Substitute: $y-2(9-3y)=-3$, so $7y=15$ and $y=15/7$; then $z=18/7$ and $x=6-15/7-18/7=9/7$.

**Answer.** $(9/7,\,15/7,\,18/7)\approx(1.2857,2.1429,2.5714)$.

**Check.** $2(9/7)-15/7+18/7=21/7=3$, and $9/7+30/7-18/7=21/7=3$.

### Common mistake

Eliminating the same variable twice in a way that repeats one equation, leaving two equations in three unknowns and a one-parameter family.
