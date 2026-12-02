# Heun's Method

**Heun's method:** A second-order Runge-Kutta step. From $(t_0,y_0)$ with step $h$, form the Euler predictor $y^* = y_0 + h f(t_0,y_0)$, then correct with the average of the slopes at the two ends: $y_1 = y_0 + \frac{h}{2}(f(t_0,y_0) + f(t_0+h,y^*))$.

## Predict, then correct

Euler's method uses only the slope at the start, so it ignores how the slope changes across the step. Heun evaluates the slope again at the predicted endpoint and averages the two, which cancels the first-order error and leaves an error of order $h^3$ per step.

## Worked: y' = y

1. With $y(0)=1$ and $h=0.1$, the predictor is $1 + 0.1(1) = 1.1$.
2. The slopes are 1 at the start and 1.1 at the predictor.
3. The corrector is $1 + 0.05(2.1) = 1.105$, close to $e^{0.1} \approx 1.10517$.

## Error and stability

Heun's method is second-order: halving $h$ cuts the global error by about four. It is explicit and easy to implement, but like all explicit methods it has a stability limit on $h$ for stiff equations. RK4 averages four slopes and is fourth-order, at four evaluations per step instead of two.

## Theorem (Heun's method is second order)

The predictor-corrector pair
$$\tilde y_{n+1}=y_n+hf(t_n,y_n),\qquad y_{n+1}=y_n+\frac h2\bigl(f(t_n,y_n)+f(t_{n+1},\tilde y_{n+1})\bigr)$$
has local error $O(h^3)$ and global error $O(h^2)$; its stability function is $1+z+z^2/2$ on $y'=\lambda y$.

## Proof

Expand the corrector in $h$: $\tilde y_{n+1}=y(t_n)+hf_n+O(h^2)$, so $f(t_{n+1},\tilde y_{n+1})=f_n+h(f_t+f_yf)+O(h^2)$. The average $\frac h2(2f_n+h(f_t+f_yf))$ equals $hf_n+\frac{h^2}{2}\dot f$, which is the Taylor expansion of $y(t_{n+1})$ to second order, so the local defect is $O(h^3)$ and the same Gronwall argument as for Euler raises it to $O(h^2)$ globally.

## Worked example

$y'=-2y$, $y(0)=1$, $h=0.1$, one step.

**Step 1.** Predictor: $\tilde y_1=0.8$.

**Step 2.** Derivatives: $f_0=-2$, $f_1=-1.6$.

**Step 3.** Corrector: $y_1=1+0.05(-3.6)=0.82$.

**Answer.** $y_1=0.82$ against the exact $0.81873$, an error of $0.0013$ where Euler gave $0.019$.

**Check.** The stability function $1+z+z^2/2$ at $z=-0.2$ gives $0.82$ exactly.

### Common mistake

Evaluating the corrector with the same derivative twice, which collapses the method back to Euler and silently loses the second order.
