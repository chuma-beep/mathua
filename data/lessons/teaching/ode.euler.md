# Euler's Method

**Euler's method:** for $y' = f(x, y)$ with $y(x_0) = y_0$ and step $h$, advance by $y_{n+1} = y_n + h f(x_n, y_n)$ with $x_{n+1} = x_n + h$. It walks the tangent line at each step to trace the solution curve.

## Worked: one step for y' = y

Estimate $y(0.1)$ for $y' = y$, $y(0) = 1$, with $h = 0.1$:
1. Slope at the start: $f(0, 1) = 1$.
2. Step: $y_1 = 1 + 0.1 \cdot 1 = 1.1$.
3. Compare: exact $y(0.1) = e^{0.1} \approx 1.1052$, so the error is about 0.0052.

So one Euler step replaces the true curve by its tangent over a short run.

## Worked: a second step and its error

Continue the same problem to $x = 0.2$:
1. Slope at $(0.1, 1.1)$: $f = 1.1$.
2. Step: $y_2 = 1.1 + 0.1 \cdot 1.1 = 1.21$.
3. Compare: exact $e^{0.2} \approx 1.2214$, so the error has grown to about 0.0114.

So errors accumulate: each step inherits the last step's error and adds fresh tangent error.

## Error shrinks linearly with h

Each step's local error is $O(h^2)$, but a run of length 1 needs $1/h$ steps, leaving global error $O(h)$. Halving $h$ halves the error at double the cost, the price of a first-order method.

## Theorem (order and stability of forward Euler)

For $y'=f(t,y)$ with $f$ Lipschitz, forward Euler $y_{n+1}=y_n+hf(t_n,y_n)$ has local error $O(h^2)$ and global error $O(h)$. On the test equation $y'=\lambda y$ it is stable exactly when $|1+h\lambda|\le1$, the disc of radius 1 centred at $-1$.

## Proof

Taylor expansion gives $y(t_{n+1})=y(t_n)+hf(t_n,y(t_n))+\tfrac{h^2}{2}y''(\xi)$, so the local defect is $\tfrac{h^2}{2}y''(\xi)$. Summing $N=T/h$ local defects and using the Lipschitz constant to propagate them (the discrete Gronwall argument) gives a global bound $Ch$ with $C$ depending on $\max|y''|$ and $e^{LT}$. For the test equation the recursion is $y_{n+1}=(1+h\lambda)y_n$, which decays to zero precisely when $|1+h\lambda|\le1$.

## Worked example

Solve $y'=-2y$, $y(0)=1$, with $h=0.1$ for two steps.

**Step 1.** $y_1=1+0.1(-2\cdot1)=0.8$.

**Step 2.** $y_2=0.8+0.1(-2\cdot0.8)=0.64$.

**Step 3.** The exact values are $e^{-0.2}=0.81873$ and $e^{-0.4}=0.67032$, so the errors are $0.019$ and $0.030$, roughly doubling as expected from a first-order method.

**Answer.** $y_2=0.64$ against the exact $0.67032$.

**Check.** $h\lambda=-0.2$ lies in the stability disc, and the error ratio $0.030/0.019\approx1.6$ is consistent with first order.

### Common mistake

Calling forward Euler unconditionally stable. With $\lambda=-50$ and $h=0.1$ the factor is $1-5=-4$, so the numerical solution oscillates and diverges although the true solution decays.
