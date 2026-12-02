# The roots of the characteristic equation

## From the equation to the polynomial

Replacing each derivative in a constant-coefficient equation by a power of an unknown turns the equation into a polynomial. That polynomial is the characteristic equation, and its roots decide the solutions.

The substitution works because an exponential differentiates into a multiple of itself, so powers of the unknown stand in for derivatives.

## The coefficients as sums and products

For a quadratic characteristic equation the two roots sum to the negation of the linear coefficient over the leading one, and they multiply to the constant over the leading one. So the coefficients carry the answers without the roots being found.

That is why a question can ask about the sum or the product of the roots, and why the discriminant alone tells whether the solutions oscillate.

## Why the sum matters

The sum decides the sign of the real parts when the roots are complex, and therefore whether solutions grow or decay. The product decides whether the roots differ in sign, which decides the shape of the solution.

Reading the coefficients for those two facts is faster than solving, and it is what a stability question is really asking.

## Theorem (elementary symmetric functions of the characteristic roots)

For $y^{(n)}+a_{n-1}y^{(n-1)}+\cdots+a_0y=0$ with characteristic polynomial $p(r)$, the roots $r_1,\dots,r_n$ satisfy $\sum r_i=-a_{n-1}$ and $\prod r_i=(-1)^na_0$, and in general the coefficients are elementary symmetric functions of the roots.

## Proof

Factor $p(r)=\prod(r-r_i)$ over $\mathbb C$ and expand. The coefficient of $r^{n-1}$ is $-\sum r_i$, which must equal $a_{n-1}$; the constant term is $(-1)^n\prod r_i$, which must equal $a_0$. The intermediate coefficients are the higher elementary symmetric functions with alternating signs, by the same expansion.

## Worked example

Take $y''-3y'+2y=0$.

**Step 1.** $p(r)=r^2-3r+2=(r-1)(r-2)$, roots $1$ and $2$.

**Step 2.** Sum $3=-a_1=3$; product $2=a_0=2$.

**Step 3.** The general solution is $C_1e^{t}+C_2e^{2t}$, and with $y(0)=1$, $y'(0)=0$ it is $2e^{t}-e^{2t}$... solving: $C_1+C_2=1$, $C_1+2C_2=0$ gives $C_2=-1$, $C_1=2$.

**Answer.** Roots $\{1,2\}$ with sum 3 and product 2; solution $2e^t-e^{2t}$.

**Check.** $y(0)=2-1=1$ and $y'(0)=2-2=0$.

### Common mistake

Using $a_{n-1}$ with the wrong sign. The sum of roots is $-a_{n-1}$, so a repeated root or a sign error shows up immediately in a check against the coefficient.
