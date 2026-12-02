# Reduction of Order

**Reduction of order:** Given one nonzero solution $y_1$ of a second-order linear homogeneous ODE, substituting $y = y_1 v$ produces a first-order equation for $v'$. Solving it and integrating gives a second, independent solution $y_2 = y_1 v$.

## One solution buys the second

The substitution works because the $y_1 v$ terms cancel: $y_1$ already solves the homogeneous equation, so what remains involves only $v'$ and $v''$. Setting $w = v'$ drops the order by one, and $w$ is first-order linear or separable.

## Worked: y'' - y = 0

1. Take $y_1 = e^x$ and set $y = e^x v$.
2. Then $y'' - y = e^x(v'' + 2v')$, so the equation reduces to $v'' + 2v' = 0$.
3. With $w = v'$, $w' + 2w = 0$, so $w = Ce^{-2x}$ and $v = C_1 + C_2 e^{-2x}$.

The second solution is $e^x e^{-2x} = e^{-x}$, as expected.

## The reduced equation for v

In general the coefficient of $v$ vanishes and the equation becomes $v'' + (2y_1'/y_1 + p)v' = 0$. The Wronskian identity turns the integrating factor into $1/y_1^2$, giving $v = \int e^{-\int p\,dx}/y_1^2\,dx$. The method needs $y_1$ nonzero on the interval, because it divides by $y_1$.

## Theorem (reduction of order)

If $y_1>0$ solves $y''+Py'+Qy=0$ on an interval, then a second independent solution is
$$y_2=y_1\int^x\frac{e^{-\int^s P}}{y_1(s)^2}\,ds .$$

## Proof

Set $y=y_1v$. Then $y''+Py'+Qy=v(y_1''+Py_1'+Qy_1)+y_1v''+(2y_1'+Py_1)v'=y_1v''+(2y_1'+Py_1)v'$. The first term vanishes because $y_1$ solves the equation, leaving a first-order equation for $w=v'$: $w'+(\frac{2y_1'}{y_1}+P)w=0$, whose integrating factor is $y_1^2e^{\int P}$. Hence $w=Ce^{-\int P}/y_1^2$ and one integration gives the formula; the resulting $y_2$ is independent since $v$ is not constant.

## Worked example

For $y''-\frac{2}{x}y'+\frac{2}{x^2}y=0$ on $x>0$, take $y_1=x$.

**Step 1.** $P=-2/x$, so $e^{-\int P}=e^{2\ln x}=x^2$.

**Step 2.** Then $y_2=x\int x^2/x^2\,dx=x\cdot x=x^2$.

**Answer.** $y=C_1x+C_2x^2$, consistent with the Euler equation it is.

**Check.** For $y=x^2$: $y''-\frac2x y'+\frac{2}{x^2}y=2-4+2=0$.

### Common mistake

Using $y_1^2$ in the denominator but omitting the exponential factor. Both are needed; the exponential is what makes the combination a total derivative.
