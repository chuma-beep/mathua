# Volterra Integral Equations

**Volterra of the second kind:** $y(x) = f(x) + \int_0^x K(x,t) y(t) dt$ with continuous kernel $K$, the upper limit moves with $x$, so the past accumulates. Continuous $K$ and $f$ guarantee exactly one continuous solution.

## Worked: differentiating back to an ODE

Solve $y(x) = 1 + \int_0^x 2y(t) dt$:
1. Differentiate: $y' = 2y$ (the integral's upper limit gives the integrand at $x$).
2. Read the initial value from the equation at $x = 0$: $y(0) = 1$.
3. Solve $y' = 2y$, $y(0) = 1$: $y = e^{2x}$, so $y(1) = e^2$.

So convolution-free Volterra equations with constant kernels are ODEs in disguise.

## Worked: Picard iterates converge

Build $y(x) = 1 + \int_0^x y(t) dt$ by iteration from $y_0 = 1$:
1. $y_1 = 1 + \int_0^x 1 \, dt = 1 + x$.
2. $y_2 = 1 + \int_0^x (1 + t) dt = 1 + x + x^2/2$.
3. The pattern is the exponential series: $y_n \to e^x$.

So Picard iteration converges to the unique solution, the same $e^x$ that differentiation gives.

## Resolvent and Laplace routes

Repeated kernels sum to the resolvent $R$ with $y = f + \int R f$ (a Neumann series that always converges for Volterra), and convolution kernels $K(x - t)$ surrender to Laplace transforms. Differentiate when the kernel is simple; iterate or transform otherwise.

## Theorem (differentiating a Volterra equation)

If $y(x)=f(x)+\int_0^xK(x,s)y(s)ds$ with $f,K$ differentiable, then
$$y'(x)=f'(x)+K(x,x)y(x)+\int_0^x\partial_xK(x,s)y(s)\,ds,$$
so a Volterra equation is equivalent to an initial value problem.

## Proof

Differentiate the integral with respect to the upper limit using Leibniz's rule: the boundary term contributes $K(x,x)y(x)$ because the integrand evaluated at $s=x$ is $K(x,x)y(x)$ and the upper limit has derivative 1. The remaining term differentiates the kernel under the integral sign, which is legitimate when $\partial_xK$ is continuous.

## Worked example

Solve $y=1+\int_0^xy(s)ds$.

**Step 1.** Differentiating, $y'=y$ with $y(0)=1$ from the equation at $x=0$.

**Step 2.** The solution is $y=e^x$.

**Step 3.** Check the integral form: $1+\int_0^xe^sds=1+e^x-1=e^x$.

**Answer.** $y=e^x$.

**Check.** Both the differential form $y'=y$ and the integral form hold, and they must agree by the theorem.

### Common mistake

Differentiating without the boundary term $K(x,x)y(x)$, which happens exactly when the kernel depends on $x$ and changes the equation's order.
