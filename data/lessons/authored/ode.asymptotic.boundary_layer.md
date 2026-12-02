# Boundary layers

A boundary layer is the region where a rapidly varying term balances the highest derivative. Its thickness is found by balancing the two terms that would otherwise be unbalanced.

## Balancing

Stretch the independent variable as a power of the parameter. The derivative terms scale with different powers, and the layer exponent is the value that makes the two dominant terms comparable.

## Thickness

For a second-order equation whose highest derivative carries the parameter, the layer width is the parameter itself. A smaller parameter gives a thinner layer and a steeper transition.

## Matching

The inner solution as its scaled variable tends to the outer region must equal the outer solution as the boundary is approached. That limit fixes the free constant of the inner solution.

To check your understanding, stretch the variable, solve for the exponent and take the inner limit.

The layer thickness is a scaling law, and the exponent comes from an algebraic balance rather than from solving the equation.

## Theorem (where the layer sits and how thick it is)

For $\varepsilon y''+a(x)y'+b(x)y=0$ with $a>0$ on $[0,1]$, a boundary layer of width $O(\varepsilon)$ forms at $x=0$; for $a<0$ it forms at $x=1$. The outer solution solves $ay'+by=0$, and the layer variable is $\tau=x/\varepsilon$.

## Proof

Suppose the solution varies on $O(1)$ scales: then $\varepsilon y''$ is negligible and $ay'+by=0$ holds. The approximation cannot satisfy the boundary condition at the end where the neglected term is needed to turn the solution, and the sign of $a$ decides which end that is: writing $\tau=x/\varepsilon$ gives $y_{\tau\tau}+a(0)y_\tau=0$, whose decaying solution exists only when the layer is on the side where $a$ pushes the correction into the interval.

## Worked example

Solve $\varepsilon y''+y'+y=0$, $y(0)=0$, $y(1)=1$, with $\varepsilon=0.01$.

**Step 1.** Outer: $y'+y=0$, so $y_o=Ce^{-x}$; the condition at $x=1$ gives $C=e$, so $y_o=e^{1-x}$.

**Step 2.** Inner: $y_{\tau\tau}+y_\tau=0$, so $y_i=A+Be^{-\tau}$ with $y_i(0)=0$ giving $B=-A$.

**Step 3.** Matching $y_i(\infty)=A$ to $y_o(0)=e$ gives $A=e$, so $y=e^{1-x}-e^{1-x/\varepsilon}$.

**Answer.** $y\approx e^{1-x}-e\,e^{-x/0.01}$, a layer of thickness $0.01$.

**Check.** At $x=0$ both terms give $e-e=0$; at $x=0.05$ the second term is $e\cdot e^{-5}=0.0183$, already small against $e^{0.95}=2.586$.

### Common mistake

Putting the layer at the wrong end. For $a<0$ the same equation has its layer at $x=1$, and a solution built at $x=0$ diverges.
