# Singular perturbation

A singular perturbation multiplies the highest derivative, so the limit equation has fewer boundary conditions and the expansion fails in a thin layer. The parameter changes the order of the problem, not just its coefficients.

## Loss of order

Setting the parameter to zero removes the highest derivative. A second-order equation becomes first order, and one boundary condition can no longer be satisfied by the reduced equation.

## The outer solution

The outer solution solves the reduced equation and satisfies the boundary conditions it can reach. It is accurate away from the layer where the removed derivative matters.

## The inner layer

Rescaling the independent variable by the parameter restores the second derivative. The scaled equation balances the two highest derivatives, and its solution supplies the boundary condition the outer solution lost.

To check your understanding, set the parameter to zero, solve the reduced equation and rescale the variable.

A singular perturbation is recognised by the order drop, and the missing boundary condition is always paid back inside a layer.

## Theorem (singular perturbation loses the leading derivative)

The problem $\varepsilon y''+y=0$, $y(0)=0$, $y(1)=1$ has the exact solution $y=\sin(x/\sqrt\varepsilon)/\sin(1/\sqrt\varepsilon)$. The reduced problem $y=0$ satisfies the left condition but not the right, so the perturbation is singular and the solution oscillates on the scale $\sqrt\varepsilon$ with no limit as $\varepsilon\to0$.

## Proof

The characteristic roots are $\pm i/\sqrt\varepsilon$, so every solution is a combination of $\sin(x/\sqrt\varepsilon)$ and $\cos(x/\sqrt\varepsilon)$. Imposing $y(0)=0$ leaves the sine, and $y(1)=1$ fixes the amplitude $1/\sin(1/\sqrt\varepsilon)$, which is of order one but wildly sensitive: at values where $1/\sqrt\varepsilon$ is close to a multiple of $\pi$ the amplitude blows up. Hence there is no convergent limit, and the reduced equation of first order cannot carry both conditions.

## Worked example

Take $\varepsilon=0.01$, so $1/\sqrt\varepsilon=10$.

**Step 1.** $\sin10=-0.54402$, so the amplitude is $1/(-0.54402)=-1.8382$.

**Step 2.** $y(0.5)=-1.8382\sin5=-1.8382(-0.95892)=1.7627$.

**Step 3.** A neighbouring value $\varepsilon=0.0102$ gives $1/\sqrt\varepsilon=9.902$, $\sin=-0.4571$, amplitude $-2.188$: the answer moves by $20\%$ for a $2\%$ change in $\varepsilon$.

**Answer.** $y(x)=\sin(x/\sqrt\varepsilon)/\sin(1/\sqrt\varepsilon)$, ill-conditioned as $\varepsilon\to0$.

**Check.** $y''=-\frac{1}{\varepsilon}\sin(x/\sqrt\varepsilon)/\sin(1/\sqrt\varepsilon)=-\frac1\varepsilon y$, so $\varepsilon y''+y=0$, and the boundary values hold.

### Common mistake

Applying the outer solution and ignoring the missing boundary value, or assuming the limit exists. Here the layers are infinitely many, spaced $\pi\sqrt\varepsilon$ apart.
