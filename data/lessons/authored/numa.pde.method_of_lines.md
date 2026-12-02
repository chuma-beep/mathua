# The method of lines

The method of lines discretises space first and leaves time continuous. The partial differential equation becomes a system of ordinary differential equations that any ODE solver can advance.

## Semi-discrete system

Each interior node contributes one equation for its unknown. With n interior nodes the system has n components and a banded Jacobian.

## Stiffness

Diffusion discretisation produces eigenvalues spread over a wide range, so the system is stiff. Explicit solvers then need very small steps.

## Choice of solver

Implicit solvers handle the stiffness but need a linear solve per step. The spatial and temporal errors must be balanced.

To check your understanding, discretise space, inspect the eigenvalues and balance both errors.

The method of lines turns a PDE into a stiff ODE system with structure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (discretising space leaves a stiff ODE system)

Replacing $u_{xx}$ by central differences on a grid of spacing $h$ gives the ODE system $\dot U=AU$, where the eigenvalues of $A$ lie in $[-4/h^2,0]$; its stiffness ratio grows like $h^{-2}$, so an explicit time integrator needs $k=O(h^2)$.

## Proof

The matrix $A$ is $h^{-2}$ times the discrete Laplacian, whose eigenvalues are $-\frac{4}{h^2}\sin^2(j\pi h/2)$ for $j=1,\dots,n$. The largest magnitude is at $j=n$, close to $4/h^2$, while the smallest is at $j=1$, close to $\pi^2$; their ratio is therefore about $4/(\pi^2h^2)$, and an explicit method's stability limit $k\lesssim2/|\lambda_{\max}|$ is $O(h^2)$.

## Worked example

**Step 1.** $h=0.01$, so the grid has 100 interior points.
**Step 2.** $|\lambda_{\max}|\approx4/h^2=40{,}000$ and $|\lambda_{\min}|\approx\pi^2=9.87$.
**Step 3.** Stiffness ratio $4053$; an explicit method needs $k\le2/40{,}000=5\times10^{-5}$.

**Answer.** stiffness ratio $4.05\times10^{3}$, explicit step limit $5\times10^{-5}$.

**Check.** Resolving the slow mode would need only $k\approx0.1$, so the explicit method is 2000 times more expensive than accuracy requires.

### Common mistake

handing the semi-discrete system to an explicit solver and concluding the model is wrong; the stiffness comes from the spatial discretisation, not the physics.
