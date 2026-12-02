# The shooting method

The shooting method turns a boundary-value problem into an initial-value problem with an unknown initial slope.

## Choose an initial slope

Replace the missing initial derivative by a parameter m. Solve the initial-value problem from the left boundary. The computed value at the right boundary is a function of m.

## Integrate to the boundary

The integration uses any accurate ODE solver. The residual is the computed right value minus the prescribed right value. A zero residual means the chosen slope is correct.

## Update the slope

Use a root-finding step such as the secant method to update m. Repeat until the residual is small. The final trajectory satisfies both boundary conditions.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (the shooting method)

The boundary value problem $y''=f(x,y,y')$, $y(a)=\alpha$, $y(b)=\beta$ is equivalent to finding $s$ with $Y(b;s)=\beta$, where $Y(\cdot;s)$ solves the initial value problem with $Y(a)=s$. For linear problems $Y(b;s)$ is affine in $s$ and one evaluation of two initial problems determines $s$ exactly; for nonlinear problems a root-finder such as the secant method is applied to $\phi(s)=Y(b;s)-\beta$.

## Proof

Existence and uniqueness of the initial value problem give a well-defined map $s\mapsto Y(b;s)$. A solution of the boundary value problem is exactly a zero of $\phi$. In the linear case, superposition writes $Y(x;s)=u(x)+s\,v(x)$ with $u$ solving the problem with zero initial value and $v$ with unit initial slope, so $\phi$ is affine and invertible whenever $v(b)\neq0$; otherwise the problem inherits the non-uniqueness of the homogeneous one.

## Worked example

Solve $y''=-y$, $y(0)=0$, $y(\pi/2)=1$ by shooting.

**Step 1.** With $Y(0)=0$, $Y'(0)=s$, the solution is $Y=s\sin x$.

**Step 2.** $\phi(s)=s\sin(\pi/2)-1=s-1$, so $s=1$.

**Answer.** $y=\sin x$.

**Check.** The same answer as the direct solve, and $\phi$ is affine with slope $v(\pi/2)=1\neq0$.

### Common mistake

Iterating on the boundary value directly without re-solving the initial problem each time. Each trial slope needs a full integration; using a stale trajectory makes the secant update meaningless.
