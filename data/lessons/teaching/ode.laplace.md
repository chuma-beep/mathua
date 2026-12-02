# Laplace Transforms

The **Laplace transform** converts a differential equation into an algebraic equation. It is especially useful for initial value problems and discontinuous forcing functions.

## Definition

$$\mathcal{L}\{f(t)\} = F(s) = \int_0^{\infty} e^{-st} f(t) dt$$

## Key Transforms

| $f(t)$ | $F(s)$ |
|--------|--------|
| 1 | $\frac{1}{s}$, $s > 0$ |
| $t^n$ | $\frac{n!}{s^{n+1}}$, $s > 0$ |
| $e^{at}$ | $\frac{1}{s-a}$, $s > a$ |
| $\sin(at)$ | $\frac{a}{s^2 + a^2}$, $s > 0$ |
| $\cos(at)$ | $\frac{s}{s^2 + a^2}$, $s > 0$ |
| $t^n e^{at}$ | $\frac{n!}{(s-a)^{n+1}}$, $s > a$ |
| $e^{at}\sin(bt)$ | $\frac{b}{(s-a)^2 + b^2}$ |
| $e^{at}\cos(bt)$ | $\frac{s-a}{(s-a)^2 + b^2}$ |

## Transform of Derivatives

$$\mathcal{L}\{y'\} = sY(s) - y(0)$$
$$\mathcal{L}\{y''\} = s^2Y(s) - sy(0) - y'(0)$$

## Solution Method

1. Take Laplace transform of both sides of the ODE.
2. Solve for $Y(s)$.
3. Take the inverse Laplace transform to find $y(t)$.

**Example 1:** Solve $y'' + y = 1$, $y(0) = 0$, $y'(0) = 0$.

Transform: $s^2Y - 0 - 0 + Y = \frac{1}{s}$
$Y(s^2 + 1) = \frac{1}{s}$
$Y = \frac{1}{s(s^2 + 1)} = \frac{1}{s} - \frac{s}{s^2 + 1}$ (partial fractions)

Inverse: $y(t) = 1 - \cos t$

**Example 2:** Solve $y'' - 3y' + 2y = e^{3t}$, $y(0) = 1$, $y'(0) = 0$.

Transform: $s^2Y - s - 3(sY - 1) + 2Y = \frac{1}{s-3}$
$(s^2 - 3s + 2)Y - s + 3 = \frac{1}{s-3}$
$Y = \frac{s - 3 + \frac{1}{s-3}}{(s-1)(s-2)}$

Inverse: $y(t) = \frac{1}{2}e^{3t} + e^{t} - \frac{1}{2}e^{2t}$ (after partial fractions)

## Theorem (linearity and the derivative rule)

For $f$ piecewise continuous of exponential order, $F(s)=\int_0^\infty e^{-st}f(t)\,dt$ converges for $\Re s$ large and
$$\mathcal L\{f'\}=sF(s)-f(0^+).$$
More generally $\mathcal L\{f^{(n)}\}=s^nF-\sum_{k=0}^{n-1}s^{n-1-k}f^{(k)}(0^+)$.

## Proof

Integrate by parts: $\int_0^\infty e^{-st}f'(t)\,dt=\bigl[e^{-st}f(t)\bigr]_0^\infty+s\int_0^\infty e^{-st}f(t)\,dt=-f(0^+)+sF(s)$, the boundary term at infinity vanishing because $f$ has exponential order and $\Re s$ exceeds that order. Iterating gives the $n$-th rule. Linearity is linearity of the integral.

## Worked example

Compute $\mathcal L\{1\}$, $\mathcal L\{t\}$ and $\mathcal L\{e^{at}\}$.

**Step 1.** $\int_0^\infty e^{-st}dt=1/s$ for $\Re s>0$.

**Step 2.** By parts, $\int_0^\infty te^{-st}dt=1/s^2$.

**Step 3.** $\int_0^\infty e^{-(s-a)t}dt=1/(s-a)$ for $\Re s>\Re a$.

**Answer.** $1/s$, $1/s^2$ and $1/(s-a)$.

**Check.** The derivative rule with $f=t$, $F=1/s^2$: $sF-f(0)=1/s-0=\mathcal L\{1\}$, as it must.

### Common mistake

Ignoring the region of convergence. The transform of $e^{at}$ exists only for $\Re s>\Re a$, and the initial-value rule uses $f(0^+)$ from the right, not $f(0^-)$.
