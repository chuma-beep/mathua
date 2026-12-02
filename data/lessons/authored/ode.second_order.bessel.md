# Bessel functions

Bessel functions solve the Bessel equation and appear in cylindrical boundary-value problems.

## Identify the Bessel order

The order is the parameter nu in the Bessel equation. It controls the behaviour near the origin and the recurrence. Integer and half-integer orders have especially simple forms.

## Use the recurrence

The recurrence relates J sub nu plus 1, J sub nu and J sub nu minus 1. It lets a value at one order be computed from neighbouring orders. The recurrence is the discrete analogue of a derivative identity.

## Evaluate a Bessel value

Use the series or the recurrence at a chosen point. The value at zero is one for order zero and zero for positive order. The answer is a number, not a closed elementary function.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Bessel functions)

The equation $x^2y''+xy'+(x^2-n^2)y=0$ has the solution $J_n(x)=\sum_{k\ge0}\frac{(-1)^k}{k!\,\Gamma(k+n+1)}\bigl(\tfrac{x}{2}\bigr)^{2k+n}$, bounded at $0$ for integer $n\ge0$; a second independent solution $Y_n$ is unbounded at $0$. On $[0,1]$ the functions $J_n(j_{n,k}x)$ are orthogonal with weight $x$, where $j_{n,k}$ are the zeros of $J_n$.

## Proof

Frobenius at $x=0$ gives indicial roots $\pm n$. The root $+n$ produces the displayed series by the recursion $a_k=-a_{k-1}/(k(k+2n))$, whose coefficients stay positive in sign alternating; the second root needs the logarithmic companion. Orthogonality follows from Sturm-Liouville form $(xy')'+ (x-\frac{n^2}{x})y=0$ with weight $x$, integrated over $[0,1]$ with the boundary conditions implied by regularity at $0$ and the chosen zero at $1$.

## Worked example

Evaluate $J_0(1)$ from the first four terms.

**Step 1.** $J_0(1)=1-\frac{1}{4}+\frac{1}{64}-\frac{1}{2304}$.

**Step 2.** Those terms are $1-0.25+0.015625-0.000434$.

**Answer.** $J_0(1)\approx0.7652$, and indeed $J_0(0)=1$, $J_0'(0)=0$.

**Check.** The next term is $+\frac{1}{147456}\approx7\times10^{-6}$, so the truncation error is below $10^{-5}$.

### Common mistake

Using weight 1 in the orthogonality relation. The weight is $x$, so the inner product of two Bessel modes carries an extra factor of $x$ in the integrand.
