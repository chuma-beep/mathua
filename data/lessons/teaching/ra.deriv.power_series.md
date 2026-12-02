# Power Series

**Power series:** a series of coefficients times powers of a variable; it converges inside a radius and diverges outside, and inside it may be differentiated and integrated term by term.

## Radius of convergence

A power series is a series of the form the sum of coefficients times powers of the variable. For every such series there is a radius of convergence, a number or the symbol infinity, such that the series converges absolutely strictly inside the interval of that radius about the centre and diverges strictly outside it. The radius is found from the coefficients by the root test or the ratio test, and it is the limit of the reciprocal of the n-th root of the coefficients. At the two endpoints the test is silent and the behaviour must be settled separately.

## Term-by-term operations

Inside its radius a power series can be added, multiplied, differentiated and integrated term by term, and the result is another power series with the same radius except possibly at the endpoints. Term-by-term differentiation and integration are justified by the uniform convergence of the series on compact subintervals strictly inside the radius. This is what makes power series the workhorse of analysis: a function given by a series can be manipulated as if it were a polynomial, and each operation produces a new series that represents the new function.

## Worked: a geometric radius

For the series whose general term is a constant to the n times the power, the ratio of successive terms is the constant times the variable, so the ratio test asks for the absolute value of that product to be below one. The series therefore converges when the variable is within the reciprocal of the constant and diverges beyond it, giving a radius equal to one over the constant. For a constant of ten the series converges inside a tenth of the centre, which is the geometric series rescaled.

## Theorem (Radius of convergence and uniform convergence on compacta)

For a power series $\sum a_n x^n$ let $R = 1/\limsup |a_n|^{1/n}$ with the usual conventions. The series converges absolutely for $|x| < R$, diverges for $|x| > R$, and converges uniformly on every compact subset of $(-R,R)$.

## Proof

Apply the root test to the terms: $\limsup |a_n x^n|^{1/n} = |x|/R$, so absolute convergence holds when $|x| < R$. Uniform convergence on $[-r,r]$ for $r < R$ follows from the M-test with $|a_n x^n| \le |a_n|r^n$ and the absolute convergence at $r$.

## Worked example

Find the radius for $\sum x^n/n$ and check the endpoints.

**Step 1.** $|a_n|^{1/n} = n^{-1/n} \to 1$, so $R = 1$.

**Step 2.** At $x = 1$ the series is harmonic and diverges.

**Step 3.** At $x = -1$ it is the alternating harmonic series and converges to $-\ln 2$.

**Answer.** $R = 1$, with divergence at $1$ and conditional convergence at $-1$.

**Check.** The partial sum at $x = -1$ with ten terms is $-1 + 1/2 - \cdots - 1/10 \approx -0.6456$, moving toward $-\ln 2 \approx -0.6931$.

### Counterexample

Uniform convergence on $(-R,R)$ does not extend to the closed interval. For $\sum x^n$ the radius is $1$ and the sum is $1/(1-x)$ on $(-1,1)$, but the convergence is not uniform on $(-1,1)$: the tail at $x$ is $x^{N+1}/(1-x)$, which is unbounded as $x \to 1$. On the compact subinterval $[-r,r]$ it is uniform, and the failure is exactly at the boundary.
