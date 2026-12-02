# Homogeneous Differential Equations

A first-order ODE is **homogeneous** if it can be written as:

$$\frac{dy}{dx} = F\left(\frac{y}{x}\right)$$

## Substitution Method

Use the substitution $v = \frac{y}{x}$, so $y = vx$ and $\frac{dy}{dx} = v + x\frac{dv}{dx}$.

The equation becomes:
$$v + x\frac{dv}{dx} = F(v)$$
$$x\frac{dv}{dx} = F(v) - v$$

This is separable in $v$ and $x$.

**Example 1:** Solve $\frac{dy}{dx} = \frac{x^2 + y^2}{xy}$.

Rewrite: $\frac{dy}{dx} = \frac{x}{y} + \frac{y}{x} = \frac{1}{v} + v$ where $v = y/x$.

Substitute $y = vx$:
$v + x\frac{dv}{dx} = \frac{1}{v} + v$
$x\frac{dv}{dx} = \frac{1}{v}$
$v dv = \frac{1}{x} dx$

Integrate: $\frac{v^2}{2} = \ln|x| + C$
$v^2 = 2\ln|x| + C$
$\frac{y^2}{x^2} = \ln(x^2) + C$
$$y^2 = x^2\ln(Cx^2)$$

**Example 2:** Solve $\frac{dy}{dx} = \frac{y + \sqrt{x^2 + y^2}}{x}$.

Divide numerator and denominator by $x$:
$\frac{dy}{dx} = \frac{y}{x} + \sqrt{1 + (\frac{y}{x})^2} = v + \sqrt{1 + v^2}$

Substitute $y = vx$:
$v + x\frac{dv}{dx} = v + \sqrt{1 + v^2}$
$x\frac{dv}{dx} = \sqrt{1 + v^2}$
$\frac{dv}{\sqrt{1 + v^2}} = \frac{dx}{x}$

Integrate: $\sinh^{-1}(v) = \ln|x| + C$
$v = \sinh(\ln|x| + C)$
$$y = x \sinh(\ln|x| + C)$$

**Note:** A homogeneous ODE is different from a linear homogeneous ODE (where $Q(x) = 0$). The term "homogeneous" has two different meanings in ODE theory.

## Theorem (constant-coefficient homogeneous equations)

For $y''+py'+qy=0$ with characteristic roots $r_\pm=\frac{-p\pm\sqrt{p^2-4q}}{2}$:
- distinct real roots: $y=C_1e^{r_+x}+C_2e^{r_-x}$;
- repeated root $r$: $y=(C_1+C_2x)e^{rx}$;
- complex roots $\alpha\pm i\beta$: $y=e^{\alpha x}(C_1\cos\beta x+C_2\sin\beta x)$.

## Proof

Substituting $y=e^{rx}$ gives $(r^2+pr+q)e^{rx}=0$, so exponentials solve exactly at the roots. In the repeated case $x e^{rx}$ is a second solution because the operator factorises as $(D-r)^2$ and $(D-r)(xe^{rx})=e^{rx}$. In the complex case the real and imaginary parts of $e^{(\alpha+i\beta)x}$ solve the equation by linearity with real coefficients, and their Wronskian $\beta e^{2\alpha x}$ is nonzero. Two independent solutions span the two-dimensional solution space, so the listed families are complete.

## Worked example

Solve $y''-3y'+2y=0$, $y(0)=0$, $y'(0)=1$.

**Step 1.** $r^2-3r+2=(r-1)(r-2)$, so roots $1,2$ and $y=C_1e^{x}+C_2e^{2x}$.

**Step 2.** $y(0)=C_1+C_2=0$; $y'(0)=C_1+2C_2=1$.

**Step 3.** Subtracting gives $C_2=1$, $C_1=-1$.

**Answer.** $y=e^{2x}-e^{x}$.

**Check.** $y''-3y'+2y=4e^{2x}-e^{x}-3(2e^{2x}-e^{x})+2(e^{2x}-e^{x})=0$, and the initial values hold.

### Common mistake

Using $e^{rx}$ twice in the repeated case. Two equal roots give one exponential, and the second solution must be multiplied by $x$.
