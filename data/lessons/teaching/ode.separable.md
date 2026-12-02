# Separable Differential Equations

A first-order differential equation is **separable** if it can be written as:

$$\frac{dy}{dx} = f(x)g(y)$$

where the right side factors into a product of a function of $x$ and a function of $y$.

## Solution Method

1. Separate variables: $\frac{1}{g(y)} dy = f(x) dx$
2. Integrate both sides: $\int \frac{1}{g(y)} dy = \int f(x) dx$
3. Solve for $y$ if possible.

**Example 1:** Solve $\frac{dy}{dx} = 2xy$.

Separate: $\frac{1}{y} dy = 2x dx$
Integrate: $\int \frac{1}{y} dy = \int 2x dx$
$$\ln|y| = x^2 + C$$
$$y = \pm e^{x^2 + C} = Ae^{x^2}$$ where $A = \pm e^C$.

**Example 2:** Solve the initial value problem $\frac{dy}{dx} = y^2$, $y(0) = 1$.

Separate: $\frac{1}{y^2} dy = dx$
Integrate: $\int y^{-2} dy = \int dx$
$$-y^{-1} = x + C$$
$$y = -\frac{1}{x + C}$$
Use $y(0) = 1$: $1 = -\frac{1}{C}$, so $C = -1$.
$$y = -\frac{1}{x - 1} = \frac{1}{1 - x}$$

**Example 3:** Solve $\frac{dy}{dx} = 3x^2 e^{-y}$.

Separate: $e^y dy = 3x^2 dx$
Integrate: $e^y = x^3 + C$
$$y = \ln(x^3 + C)$$

## Theorem (separation of variables)

Suppose $y'=f(x)g(y)$ on a rectangle where $f$ is continuous and $g$ is continuous and nonzero. Then on any interval where $y$ stays in a region with $g\neq0$,
$$\int \frac{dy}{g(y)}=\int f(x)\,dx+C.$$
If $g(y_0)=0$ the constant solution $y\equiv y_0$ is also a solution, and separation does not see it.

## Proof

Define $G(y)=\int_{y_0}^{y}ds/g(s)$ and $F(x)=\int_{x_0}^{x}f(t)\,dt$. Along a solution $x\mapsto y(x)$, the chain rule gives $\frac{d}{dx}G(y(x))=y'/g(y)=f(x)$, so $G(y(x))-F(x)$ is constant. Since $G'=1/g\neq0$, $G$ is strictly monotone and invertible, so $y$ is determined by that constant, which is exactly the displayed relation.

## Worked example

Solve $y'=xy$ with $y(0)=2$.

**Step 1.** For $y\neq0$, $y'/y=x$, so $\ln|y|=x^2/2+C$.

**Step 2.** Exponentiating, $y=Ae^{x^2/2}$; the substitution absorbs the absolute value.

**Step 3.** $y(0)=2$ forces $A=2$.

**Answer.** $y=2e^{x^2/2}$, defined for all $x$.

**Check.** $y'=2xe^{x^2/2}=xy$, and $y(0)=2$.

### Common mistake

Losing the equilibrium $y\equiv0$ by dividing by $y$ without comment. It is a genuine solution whenever $g(0)=0$, and an initial condition $y(0)=0$ selects it.
