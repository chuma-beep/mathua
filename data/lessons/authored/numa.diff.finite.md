# Finite differences for numerical derivatives

Finite differences approximate derivatives from function values at nearby points. The choice of points controls the accuracy and the error order.

## Forward difference

The forward difference is \((f(x+h)-f(x))/h\). For \(f(x)=x^2\), it equals \(2x+h\), so it carries an error of order \(h\).

A smaller step reduces the truncation error but can increase roundoff error.

The forward difference needs only one value ahead of the point.

## Central difference

The central difference is \((f(x+h)-f(x-h))/(2h)\). For \(x^2\), it equals \(2x\) exactly, so the leading error cancels.

The central difference is second-order accurate for smooth functions. It needs values on both sides of the point.

At a domain boundary the central difference may not be available.

## Second differences

The second difference \(f(x+h)-2f(x)+f(x-h)\) approximates \(h^2f''(x)\). For \(x^2\), it equals \(2h^2\).

Divide by \(h^2\) to approximate the second derivative. The same differencing pattern extends to higher derivatives.

More points usually improve the order but also amplify roundoff.

## Theorem (finite-difference errors and the optimal step)

Forward differences give $f'(x)=\frac{f(x+h)-f(x)}{h}+O(h)$ and central differences $f'(x)=\frac{f(x+h)-f(x-h)}{2h}+O(h^2)$; with rounding of size $\varepsilon$ the total error of the central form is $\frac{h^2}{6}|f^{(3)}|+\frac{\varepsilon}{h}$, minimised at $h\approx\varepsilon^{1/3}$.

## Proof

Taylor expansion gives $f(x+h)-f(x)=hf'+\frac{h^2}{2}f''+\cdots$, so dividing by $h$ leaves an $O(h)$ term; subtracting the expansion at $-h$ cancels the even terms and leaves $\frac{h^2}{6}f^{(3)}$. The rounding error in each function value is at most $\varepsilon|f|$, and dividing the difference by $2h$ amplifies it to $\varepsilon/h$. Differentiating $\frac{h^2}{6}M+\frac{\varepsilon}{h}$ gives $h=(3\varepsilon/M)^{1/3}$.

## Worked example

**Step 1.** Estimate $f'(\pi/4)$ for $f=\sin$, exact value $0.7071068$.
**Step 2.** With $h=0.1$, the central difference gives $\frac{\sin(0.8854)-\sin(0.6854)}{0.2}=0.705929$.
**Step 3.** The error is $-1.178\times10^{-3}$, matching $-h^2/6=-1.667\times10^{-3}$ in magnitude to within the $h^4$ correction.

**Answer.** $0.705929$, error $-1.178\times10^{-3}$.

**Check.** Halving $h$ to $0.05$ gives $0.706812$, error $-2.946\times10^{-4}$: the ratio is exactly $4.00$, the signature of second order.

### Common mistake

shrinking $h$ indefinitely; below about $10^{-5}$ in double precision the rounding term $\varepsilon/h$ dominates and the estimate gets worse.
