# Abel summation

Abel summation converts a sum of coefficients times a smooth weight into an integral of the partial sums. It is the discrete analogue of integration by parts.

## The identity

The sum of a(n) f(n) equals the partial sum at the top times f at the top, minus an integral of the partial sums against the derivative of f.

## Polynomial weights

When the coefficients are all one, the partial sums are the identity. Summing a polynomial then reduces to an integral of a polynomial.

## Why it helps

The identity replaces pointwise knowledge of the coefficients with knowledge of their averages. Average information is usually easier to estimate.

To check your understanding, write the boundary term, sum unit coefficients and replace coefficients by averages.

Abel summation trades a sum for an integral, and the price is only a boundary term.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Abel summation)

Let $A(x)=\sum_{n\le x}a_n$ and let $f$ be continuously differentiable on $[1,x]$. Then
$$\sum_{n\le x}a_nf(n)=A(x)f(x)-\int_1^xA(t)f'(t)\,dt.$$

## Proof

Write each $a_n=A(n)-A(n-1)$ and sum by parts:
$$\sum_{n\le x}a_nf(n)=\sum_{n\le x}A(n)f(n)-\sum_{n\le x-1}A(n)f(n+1)=A(x)f(x)+\sum_{n\le x-1}A(n)\left(f(n)-f(n+1)\right).$$
Since $f(n)-f(n+1)=-\int_n^{n+1}f'(t)\,dt$ and $A$ is constant on each interval $[n,n+1)$, the sum of integrals collapses to $-\int_1^xA(t)f'(t)\,dt$. This is the tool that converts a count into an integral, and hence into an asymptotic.

### Common mistake

Forgetting the boundary term $A(x)f(x)$: summation by parts is a telescoping identity, and dropping the end point changes the answer by a term of the same size as the sum.

## Worked example

**Step 1.** Take $a_n=1$ so $A(x)=\lfloor x\rfloor$, and $f(n)=\log n$.

**Step 2.** The theorem gives $\sum_{n\le x}\log n=\lfloor x\rfloor\log x-\int_1^x\lfloor t\rfloor\cdot\tfrac1t\,dt$.

**Step 3.** Approximating $\lfloor t\rfloor$ by $t$ turns the integral into $\int_1^x1\,dt=x-1$, so the sum is $x\log x-x+1+O(\log x)$.

**Answer.** At $x=10$: $x\log x-x=23.0259-10=13.0259$, while the exact $\log(10!)=\log 3628800=15.1044$, and the difference $2.0785$ is exactly the $O(\log x)$ error from the fractional part.

**Check.** Stirling's formula gives the same expansion, $\log(n!)=n\log n-n+\tfrac12\log(2\pi n)$, and its leading terms agree with the Abel-summation computation.
