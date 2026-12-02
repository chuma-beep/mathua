# Variation of Parameters

**Variation of parameters:** for $y'' + p(x)y' + q(x)y = g(x)$ with homogeneous basis $y_1, y_2$ and Wronskian $W = y_1 y_2' - y_1' y_2$, a particular solution is $y_p = u_1 y_1 + u_2 y_2$ where $u_1' = -y_2 g/W$ and $u_2' = y_1 g/W$. It works for any $g$, even where undetermined coefficients fails.

## Worked: the Wronskian of cos and sin

Compute $W$ for $y_1 = \cos x$, $y_2 = \sin x$:
1. Derivatives: $y_1' = -\sin x$, $y_2' = \cos x$.
2. $W = \cos x \cdot \cos x - (-\sin x) \cdot \sin x = \cos^2 x + \sin^2 x$.
3. So $W = 1$: constant, never zero, the pair is independent everywhere.

So this basis is as clean as it gets: unit Wronskian, no vanishing points.

## Worked: a constant forcing term

Solve $y'' + y = 1$ with the same basis:
1. Rates: $u_1' = -\sin x \cdot 1/1 = -\sin x$; $u_2' = \cos x \cdot 1/1 = \cos x$.
2. Integrate: $u_1 = \cos x$, $u_2 = \sin x$ (drop constants, they rebuild the homogeneous part).
3. Assemble: $y_p = \cos^2 x + \sin^2 x = 1$. Check: $y_p'' + y_p = 0 + 1 = 1$.

So the full solution is $y = C_1 \cos x + C_2 \sin x + 1$.

## It needs the homogeneous basis first

No $y_1, y_2$, no $W$, no $u_1, u_2$, the method builds on the homogeneous solution. Where both methods apply (constant coefficients, friendly $g$) they agree; variation of parameters alone survives hostile $g$ like $\sec x$.

## Theorem (variation of parameters)

Let $y_1,y_2$ be a fundamental set for $y''+Py'+Qy=0$ with Wronskian $W$. Then a particular solution of $y''+Py'+Qy=f$ is
$$y_p=-y_1\int\frac{y_2f}{W}\,dx+y_2\int\frac{y_1f}{W}\,dx .$$

## Proof

Seek $y_p=u_1y_1+u_2y_2$ with the constraint $u_1'y_1+u_2'y_2=0$. Then $y_p'=u_1y_1'+u_2y_2'$ and $y_p''=u_1y_1''+u_2y_2''+u_1'y_1'+u_2'y_2'$. Substituting into the equation kills the terms in $u_1,u_2$ because $y_i$ solve the homogeneous equation, leaving $u_1'y_1'+u_2'y_2'=f$. The two linear conditions form a system with determinant $W$, so $u_1'=-y_2f/W$ and $u_2'=y_1f/W$, and integrating gives the formula.

## Worked example

Solve $y''+y=\csc x$ on $(0,\pi)$.

**Step 1.** $y_1=\sin x$, $y_2=\cos x$, $W=-1$, so $y_p=\sin x\int\cos x\csc x\,dx-\cos x\int \sin x\csc x\,dx$.

**Step 2.** $\int\cot x\,dx=\ln\sin x$ and $\int 1\,dx=x$.

**Answer.** $y_p=\sin x\ln(\sin x)-x\cos x$, so $y=y_p+C_1\sin x+C_2\cos x$.

**Check.** $y_p''+y_p=\sin x+\cos^2x/\sin x=\frac{\sin^2x+\cos^2x}{\sin x}=\csc x$.

### Common mistake

Using $W$ without its sign, or forgetting that $f$ must be the coefficient after normalising the leading coefficient to 1.
