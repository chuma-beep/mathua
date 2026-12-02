# Riemann-Stieltjes integrals

## Riemann-Stieltjes sums

A Riemann-Stieltjes sum replaces the width \(\Delta x\) by an increment \(\Delta\alpha\), so it reads \(\sum f(t_i)(\alpha(x_i) - \alpha(x_{i-1}))\). Taking \(\alpha(x) = x\) returns the ordinary Riemann sum. Taking \(\alpha(x) = 2x\) doubles every sum, so the integral doubles as well.

## Step integrators

A step integrator concentrates the whole integral at its jumps. If \(\alpha\) jumps by 2 at \(x = 1\) and by 3 at \(x = 2\), then the integral of \(f\) is \(2f(1) + 3f(2)\). With \(f(x) = x^2\) the value is \(2 \cdot 1 + 3 \cdot 4 = 14\).

## Summing the jumps

Summing the jumps of a staircase is the standard example. On the interval from 0 to 3 with \(\alpha(x) = \lfloor x \rfloor\) the only jumps inside are at 1 and 2, each of size 1. For \(f(x) = x\) the integral is \(f(1) + f(2) = 3\). A jump at an endpoint contributes nothing to the open interval.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Compute $\int_0^1 x\,d\alpha$ for $\alpha(x)=x^2$.

The integrator is smooth, so the integral reduces to a Riemann integral with weight $\alpha'(x)=2x$:

$$\int_0^1 x\,d(x^2)=\int_0^1 x\cdot 2x\,dx=\frac23.$$

Check with Riemann-Stieltjes sums: on a partition,

$$\sum_i t_i\left(x_i^2-x_{i-1}^2\right)=\sum_i t_i(x_i+x_{i-1})\Delta x_i,$$

and the bracket tends to $2t_i$, so the sums tend to $\int_0^1 2x^2dx=2/3$.

## Derivation

For a partition $a=x_0<\dots<x_n=b$ and sample points $t_i\in[x_{i-1},x_i]$, the Riemann-Stieltjes sum is

$$\sum_{i=1}^n f(t_i)\big(\alpha(x_i)-\alpha(x_{i-1})\big).$$

If $\alpha$ is continuously differentiable, the mean value theorem gives $\Delta\alpha_i=\alpha'(\xi_i)\Delta x_i$, and the sum becomes a Riemann sum for $f\alpha'$ after an error controlled by the uniform continuity of $\alpha'$. Hence $\int f\,d\alpha=\int f\alpha'\,dx$. If $\alpha$ is a step function, each increment is zero except across a jump, where it equals the jump size, so the integral collapses to a finite sum of $f$ at the jump points weighted by the jumps. Linearity in the integrator follows directly from the sums and lets these cases be combined.
