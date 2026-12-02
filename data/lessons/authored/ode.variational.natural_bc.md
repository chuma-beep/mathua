# Natural boundary conditions

When an endpoint is free the variation does not vanish there, and stationarity adds a boundary condition. The condition is natural because the problem supplies it rather than the statement.

## Free endpoint

The perturbation is no longer required to vanish at a free endpoint. The boundary term from integration by parts survives and must vanish on its own.

## Natural condition

The surviving term is the derivative of the Lagrangian with respect to the slope evaluated at the endpoint. Setting it to zero is the natural boundary condition, and it is a condition on the slope rather than on the value.

## Mixed problems

A problem with one fixed and one free endpoint has one essential condition and one natural condition. The essential condition constrains the value, the natural condition constrains the slope, and the two together determine the integration constants.

To check your understanding, relax the endpoint constraint, evaluate the slope derivative and count the constants.

The distinction between essential and natural conditions is the variational origin of the different boundary condition types in a boundary-value problem.

## Theorem (natural boundary conditions)

If $y(b)$ is free in $J=\int_a^bL(x,y,y')dx$, then a stationary curve satisfies the Euler–Lagrange equation on $(a,b)$ together with $L_{y'}(b,y(b),y'(b))=0$; if $y(a)$ is free the condition is $L_{y'}(a)=0$.

## Proof

The first variation now has the boundary term $\bigl[L_{y'}h\bigr]_a^b$ because $h(b)\neq0$ is allowed. Stationarity for all admissible $h$ requires both the interior bracket to vanish (test functions supported away from the endpoints) and the boundary term to vanish for arbitrary $h(b)$, which is exactly $L_{y'}(b)=0$.

## Worked example

Minimise $J=\int_0^1y'^2dx$ with $y(0)=0$ and $y(1)$ free.

**Step 1.** Euler–Lagrange gives $y''=0$, so $y=c_1x+c_2$.

**Step 2.** $y(0)=0$ gives $c_2=0$; the natural condition at $1$ is $2y'(1)=0$, so $c_1=0$.

**Answer.** $y\equiv0$ and $J_{\min}=0$.

**Check.** Any other slope costs $\int_0^1c_1^2dx=c_1^2>0$; clamping $y(1)=1$ instead would force $y=x$ and $J=1$.

### Common mistake

Imposing $y(1)=0$ out of habit. The endpoint is free, and the natural condition is a statement about the derivative, not the value.
