# The CFL condition

The Courant-Friedrichs-Lewy condition says a numerical domain of dependence must contain the physical one. For advection it caps the time step at one cell crossing.

## The number

With speed \(c\), spacing \(\Delta x\) and step \(\Delta t\), the Courant number is \(C=c\Delta t/\Delta x\). Explicit advection requires \(C\le 1\).

## What it means

A signal may travel at most one cell per step. A larger step lets information outrun the stencil, and the scheme becomes unstable.

## Refinement

Halving the spacing halves the admissible time step, so the work per unit of simulated time doubles in one dimension. In two dimensions the constraint is stricter still.

To check your understanding, compute the Courant number, compare domains of dependence and halve the spacing.

The Courant number compares how far information travels with how far the stencil reaches.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the CFL condition limits the time step by the characteristic speed)

For the upwind scheme applied to $u_t+au_x=0$ with $a>0$, the Courant number $C=ak/h$ must satisfy $0\le C\le1$ for stability; the exact solution depends on data in the cone $|x-x_0|\le a(t-t_0)$, and a scheme whose numerical domain excludes that cone cannot converge.

## Proof

Von Neumann analysis gives the amplification $g=1-C(1-e^{-i\theta})$, whose modulus is $1-2C(1-C)(1-\cos\theta)$. This is at most 1 for all $\theta$ exactly when $0\le C\le1$. Geometrically, the numerical domain of dependence spans $[x-ah,x+ah]$ per step while the true one spans $[x-ak,x+ak]$, so $C\le1$ is the condition that the true cone sits inside the numerical one; violating it creates a genuine instability, not just inaccuracy.

## Worked example

**Step 1.** $a=1$, $h=0.05$, $k=0.06$, so $C=1.2$.
**Step 2.** The amplification modulus is $1-2(1.2)(-0.2)(1-\cos\theta)=1+0.48(1-\cos\theta)$, which exceeds 1 for every $\theta\neq0$.
**Step 3.** With $k=0.05$ the number is $C=1$ and the modulus is exactly 1: neutral, the upwind scheme transports without damping.

**Answer.** $C=1.2$ unstable; $k\le0.05$ required.

**Check.** At $C=0.5$ the modulus is $1-0.5(1-\cos\theta)\le1$, and the damping grows with $\theta$, which smooths the numerical solution.

### Common mistake

believing the CFL condition is about accuracy and using $C=2$ with a higher-order scheme; implicit schemes can evade the stability limit but explicit ones cannot.
