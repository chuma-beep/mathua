# Order of Convergence

**Order of convergence:** the exponent p in the relation between successive errors, $e_{k+1}$ like $e_k$ to the power p, which measures how fast an iteration improves.

## Defining the order

When the error of a method satisfies a relation in which each new error is proportional to a power of the previous one, that power is the order. Order one is linear convergence, each step cutting the error by a constant factor. Order two is quadratic, each step roughly doubling the number of correct digits, and higher orders improve still faster.

## Worked: reading the order from errors

If three successive errors are a tenth, a hundredth and a ten-thousandth, the logarithmic ratio of the last two divided by that of the first two gives two. The error is being squared at each step, so the method is quadratic. A run of errors that merely drops by a constant factor would give an order of one instead.

## Estimating the order in practice

The order is estimated from observed errors by the same logarithmic ratio, because the exact constant in the error relation is unknown. Superlinear methods have orders strictly between one and two, and the secant method's order is the golden ratio. The estimate is a diagnostic that tells you whether a method is behaving as its theory predicts.

## Theorem (the order of a root-finding method)

A method has order $p$ at $x^*$ if $|e_{k+1}|\le C|e_k|^p$ eventually, with $C>0$; bisection has $p=1$ with $C=1/2$, Newton $p=2$ with $C=|f''/(2f')|$, and the secant method $p=\varphi$.

## Proof

The definition compares successive errors through a power law, and the constants come from the Taylor expansions already derived for each method. Order $p$ means the number of correct digits is multiplied by about $p$ per step once the iterate is close, because $\log|e_{k+1}|\approx p\log|e_k|+\log C$.

## Worked example

Compare the step counts to reach $10^{-9}$ from error $10^{-1}$.
**Step 1.** Bisection: each step multiplies the error by $1/2$, needing $\log_2(10^{8})=26.6$, so 27 steps.
**Step 2.** Newton: errors $10^{-2},10^{-4},10^{-8},10^{-16}$, so four steps.
**Step 3.** Secant: order $1.618$ gives digit growth by that factor, about 8 steps.

**Answer.** 27 bisections, 4 Newton steps, 8 secant steps for the same target.

**Check.** The Newton counts match the observed 0.414, 0.00245, $1.5\times10^{-5}$, $5\times10^{-10}$ sequence of the earlier example.

### Common mistake

Reading the order as a guaranteed digit count per step regardless of the starting point; the asymptotic constant and the basin matter.
