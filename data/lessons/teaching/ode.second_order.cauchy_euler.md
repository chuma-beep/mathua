# Cauchy-Euler Equations

**Cauchy-Euler equation:** A linear equation of the form $x^2 y'' + a x y' + b y = 0$ with constant coefficients on the derivatives of descending powers of $x$. Substituting $y = x^m$ turns it into the algebraic equation $m(m-1) + a m + b = 0$.

## Powers of x as solutions

Each derivative of $x^m$ lowers the power by one and multiplies by the old exponent, so $x^2 y''$ and $x y'$ both come back as multiples of $x^m$. The powers cancel, leaving a quadratic in $m$.

## Worked: three characteristic cases

1. $x^2 y'' - 2x y' + 2y = 0$ gives $m^2 - 3m + 2 = 0$, roots 1 and 2, so $y = C_1 x + C_2 x^2$.
2. $x^2 y'' - 3x y' + 4y = 0$ gives $m^2 - 4m + 4 = 0$, a double root at 2, so $y = (C_1 + C_2 \ln x)x^2$.
3. $x^2 y'' + x y' + y = 0$ gives $m^2 + 1 = 0$, complex roots $\pm i$, so $y = C_1\cos(\ln x) + C_2\sin(\ln x)$.

## Why the substitution works

The equation is invariant under the scaling $x \mapsto cx$, which is why power functions are the natural solutions. The three root cases mirror the constant-coefficient equation, with $\ln x$ replacing $x$ in the repeated-root and oscillatory cases. The equation is singular at $x = 0$, so solutions live on an interval that avoids the origin.

## Theorem (Euler equations become constant-coefficient)

For $x^2y''+axy'+by=0$ with $x>0$, the substitution $x=e^{t}$ gives $\ddot y+(a-1)\dot y+by=0$ with derivatives in $t$, so the solutions are $x^{r}$ for the indicial roots $r^2+(a-1)r+b=0$, with $x^{r}\ln x$ in the repeated case and $x^{\alpha}\cos(\beta\ln x)$, $x^{\alpha}\sin(\beta\ln x)$ in the complex case.

## Proof

With $x=e^{t}$, $dy/dx=e^{-t}\dot y$ and $d^2y/dx^2=e^{-2t}(\ddot y-\dot y)$, so $x^2y''= \ddot y-\dot y$ and $axy'=a\dot y$; the equation becomes constant-coefficient in $t$. Its characteristic roots are the indicial roots, and translating each $e^{rt}$ back with $t=\ln x$ gives $x^{r}$.

## Worked example

Solve $x^2y''-2xy'+2y=0$ for $x>0$.

**Step 1.** Indicial equation $r(r-1)-2r+2=r^2-3r+2=0$ gives $r=1,2$.

**Step 2.** General solution $y=C_1x+C_2x^2$.

**Step 3.** Take $C_1=3$, $C_2=-1$: $y=3x-x^2$.

**Answer.** $y=C_1x+C_2x^2$.

**Check.** $y'=C_1+2C_2x$, $y''=2C_2$; then $x^2(2C_2)-2x(C_1+2C_2x)+2(C_1x+C_2x^2)=2C_2x^2-2C_1x-4C_2x^2+2C_1x+2C_2x^2=0$.

### Common mistake

Applying the constant-coefficient recipe with $r^2+ar+b$ instead of $r^2+(a-1)r+b$. The shift by one comes from $x^2y''$ contributing $\ddot y-\dot y$.
