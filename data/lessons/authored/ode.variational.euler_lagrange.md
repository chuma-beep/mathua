# The variational Euler-Lagrange equation

Stationarity of a functional under fixed endpoints gives the Euler-Lagrange equation. It is the differential equation every smooth extremal must satisfy, and its order equals the order of the Lagrangian's derivatives.

## Derivation

Differentiate the functional with respect to the variation parameter, then integrate the term containing the derivative of the perturbation by parts. The boundary term vanishes because the perturbation is zero at both endpoints.

## The equation

The remaining integral must vanish for every perturbation, so its coefficient is zero. That coefficient is the derivative of the Lagrangian with respect to the position minus the total derivative of its derivative with respect to the slope.

## Special cases

If the Lagrangian does not depend on position, the slope derivative is constant. If it does not depend on the independent variable, the Beltrami identity gives a first integral and reduces the order by one.

To check your understanding, differentiate the functional, write the coefficient and remove the position dependence.

The Euler-Lagrange equation is the variational analogue of setting a derivative to zero, and its first integrals are the variational analogue of a stationary point.

## Theorem (Euler–Lagrange equation)

If $y$ minimises $J[y]=\int_a^b L(x,y,y')\,dx$ among $C^2$ functions with fixed endpoints, and $L$ is $C^2$, then
$$\frac{\partial L}{\partial y}-\frac{d}{dx}\frac{\partial L}{\partial y'}=0\quad\text{on }[a,b].$$

## Proof

For any $h$ vanishing at $a,b$, the function $\Phi(\varepsilon)=J[y+\varepsilon h]$ has a minimum at $\varepsilon=0$, so $\Phi'(0)=0$. Differentiating under the integral gives $\Phi'(0)=\int_a^b\bigl(L_yh+L_{y'}h'\bigr)dx$. Integrating the second term by parts, the boundary term dies because $h(a)=h(b)=0$, leaving $\int_a^b\bigl(L_y-\tfrac{d}{dx}L_{y'}\bigr)h\,dx=0$ for every such $h$. By the fundamental lemma of the calculus of variations the bracket vanishes identically.

## Worked example

Minimise $J[y]=\int_0^1\bigl(y'^2+y\bigr)dx$ with $y(0)=0$, $y(1)=1$.

**Step 1.** $L_{y}=1$ and $L_{y'}=2y'$, so the equation is $1-2y''=0$.

**Step 2.** Hence $y''=\tfrac12$ and $y=\tfrac{x^2}{4}+C_1x+C_2$.

**Step 3.** $y(0)=0$ gives $C_2=0$; $y(1)=1$ gives $\tfrac14+C_1=1$, so $C_1=\tfrac34$.

**Answer.** $y(x)=\tfrac{x^2}{4}+\tfrac{3x}{4}$.

**Check.** $y''=\tfrac12$ and $1-2\cdot\tfrac12=0$; the boundary values are 0 and 1.

### Common mistake

Integrating once and forgetting the second constant, or imposing the boundary conditions before solving the second-order equation. Two data are needed because the Euler–Lagrange equation is second order in $y$.
