# Runge-Kutta 4th Order Method

**RK4:** for $y' = f(x, y)$ with step $h$, sample four slopes $k_1 = f(x_n, y_n)$, $k_2 = f(x_n + h/2, y_n + hk_1/2)$, $k_3 = f(x_n + h/2, y_n + hk_2/2)$, $k_4 = f(x_n + h, y_n + hk_3)$, then $y_{n+1} = y_n + h(k_1 + 2k_2 + 2k_3 + k_4)/6$. A weighted average of slopes instead of Euler's single tangent.

## Worked: one RK4 step for y' = y

Take $y(0) = 1$, $h = 0.1$:
1. $k_1 = 1$; $k_2 = 1 + 0.05 \cdot 1 = 1.05$; $k_3 = 1 + 0.05 \cdot 1.05 = 1.0525$; $k_4 = 1 + 0.1 \cdot 1.0525 = 1.10525$.
2. Average: $(1 + 2.1 + 2.105 + 1.10525)/6 \approx 1.0517$.
3. Step: $y_1 = 1 + 0.1 \cdot 1.0517 \approx 1.10517$.

So the four probes feel the curvature that Euler ignores.

## Worked: RK4 against Euler

Compare at $x = 0.1$ (exact $e^{0.1} \approx 1.10517$):
1. RK4 gives 1.10517: error around $10^{-7}$.
2. Euler gave 1.1: error around 0.0052.
3. Same step size, five orders of magnitude apart, the extra probes pay off.

So RK4 dominates Euler whenever function evaluations are affordable.

## Order costs evaluations

RK4 needs four evaluations per step for local error $O(h^5)$ and global error $O(h^4)$, halving $h$ cuts global error sixteenfold, versus Euler's twofold. Higher order per step beats smaller steps per order.

## Theorem (the classical fourth-order Runge-Kutta method)

With
$$k_1=f(t_n,y_n),\quad k_2=f\bigl(t_n+\tfrac h2,y_n+\tfrac h2k_1\bigr),\quad k_3=f\bigl(t_n+\tfrac h2,y_n+\tfrac h2k_2\bigr),\quad k_4=f(t_n+h,y_n+hk_3),$$
$$y_{n+1}=y_n+\frac h6(k_1+2k_2+2k_3+k_4)$$
the local error is $O(h^5)$ and the global error $O(h^4)$.

## Proof

Matching the fourth-order Taylor expansion of $y(t_{n+1})$ requires the eight order conditions $\sum b_i=1$, $\sum b_ic_i=\tfrac12$, $\sum b_ic_i^2=\tfrac13$, $\sum b_ia_{ij}c_j=\tfrac16$, $\sum b_ic_i^3=\tfrac14$, and three more; the classical tableau $b=\tfrac16(1,2,2,1)$ with $c=(0,\tfrac12,\tfrac12,1)$ satisfies all of them, which is checked by direct substitution. The local defect is therefore $O(h^5)$ and summing gives the global order.

## Worked example

$y'=y$, $y(0)=1$, $h=0.1$, one step.

**Step 1.** $k_1=1$; $k_2=1+0.05(1)=1.05$.

**Step 2.** $k_3=1+0.05(1.05)=1.0525$; $k_4=1+0.1(1.0525)=1.10525$.

**Step 3.** $y_1=1+\frac{0.1}{6}(1+2.1+2.105+1.10525)=1+0.0166667(6.31025)=1.1051708$.

**Answer.** $y_1=1.1051709$ against $e^{0.1}=1.1051702$, an error below $10^{-6}$.

**Check.** Halving $h$ should cut the error by about $16$; at $h=0.05$ the error is $4\times10^{-8}$.

### Common mistake

Using $k_3$ evaluated at $t_n+h$ rather than $t_n+h/2$, or weighting the stages equally. Both drop the method to lower order without any warning sign.
