# Differential-algebraic equations

A differential-algebraic equation carries algebraic constraints beside differential equations. The index counts how many differentiations turn the constraint into an explicit differential equation, and it controls which integrators apply.

## Semi-explicit form

The differential variables have their own equations and the algebraic variables appear only through a constraint. The constraint must hold at every time, so the initial values cannot be chosen freely.

## The index

Index one means the constraint can be solved for the algebraic variable. Index two means the constraint must be differentiated once before that is possible, and each extra differentiation raises the index by one.

## Consequences

Consistent initial values must satisfy the constraint and its derivatives. BDF and implicit Runge-Kutta methods handle index one directly, while higher index problems need an index reduction or a specialised formulation.

To check your understanding, separate differential and algebraic variables, try to solve for the algebraic variable and state the consistency requirement.

The index is the number that decides whether a general-purpose stiff solver can be applied without rewriting the model.

## Theorem (the index counts differentiations)

For a semi-explicit system $y'=f(x,y,z)$, $0=g(x,y,z)$ with $g_z$ nonsingular, the index is 1 because $z$ is determined algebraically. When $g_z$ is singular the constraint must be differentiated until it can be solved for the algebraic variable, and the number of differentiations needed is the index. The planar pendulum in Cartesian coordinates has index 3.

## Proof

For the index-1 case, the implicit function theorem gives $z=G(x,y)$ locally, so the algebraic equation can be eliminated and the system is an ODE with no hidden differentiation. For the pendulum, $x''=\lambda x$, $y''=\lambda y-g$, $x^2+y^2=L^2$: one differentiation gives $xx'+yy'=0$, a relation among velocities only; a second gives $x'^2+y'^2+x x''+y y''=0$, and substituting the accelerations yields $\lambda=(gy-v^2)/L^2$. The multiplier appears only after two differentiations of the constraint, so solving for it requires three differentiations in total, which is the index.

## Worked example

Take $L=1$, $g=9.8$, and the bob at $x=1$, $y=0$ with velocity $(0,1)$.

**Step 1.** $v^2=1$ and $gy=0$, so $\lambda=(0-1)/1=-1$.

**Step 2.** Then $x''=\lambda x=-1$ and $y''=\lambda y-g=-9.8$: the bob accelerates inward and downward, as the circular constraint demands.

**Step 3.** At that instant the constraint is satisfied to second order by this $\lambda$, which is why the projection step must use it.

**Answer.** $\lambda=-1$ for the stated data.

**Check.** One differentiates $x^2+y^2=1$ twice: $2(xx'+yy')=0$ is satisfied since $x'=0$, $y=0$; the second derivative is $2(x'^2+y'^2+xx''+yy'')=2(1-1)=0$.

### Common mistake

Handing an index-3 DAE to an explicit ODE solver. The constraint is then enforced only at the initial point and drifts linearly, so the pendulum spirals off its circle.
