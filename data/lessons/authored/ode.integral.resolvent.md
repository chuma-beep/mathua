# Resolvent kernels

The resolvent kernel sums the Neumann series of an integral operator. It turns a Fredholm equation into an explicit formula whenever the series converges.

## The geometric case

For the kernel \(\lambda K(x,t)\) with a constant \(\lambda=1/n\), the resolvent factor is \(n/(n-1)\). The series converges because \(|\lambda|\) is below one.

## The series

Truncating the Neumann series after \(N\) terms gives the \(N\)-th approximation. Each term adds one more application of the integral operator.

## The determinant

The Fredholm determinant is \(1-\lambda\) in the constant case, so its numerator is \(n-1\) when \(\lambda=1/n\). A zero determinant marks a value where the resolvent fails to exist.

To check your understanding, set the constant kernel, choose a truncation and evaluate one minus lambda.

The resolvent is the closed form of the Neumann series.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the resolvent kernel)

For a Volterra equation $y(x)=f(x)+\lambda\int_0^xK(x,s)y(s)ds$, the solution is $y=f+\lambda\int_0^xR(x,s;\lambda)f(s)ds$ with the resolvent $R=\sum_{n\ge1}\lambda^{n-1}K_n$, where $K_1=K$ and $K_{n+1}(x,s)=\int_s^xK(x,u)K_n(u,s)du$.

## Proof

Iterating the equation gives $y=\sum_{n\ge0}\lambda^nK^nf$. For Volterra kernels the iterates are supported on $s\le x$ and the series converges for every $\lambda$ because the factorial growth of the iterated integrals dominates $\lambda^n$ on a bounded interval. Collecting terms in $f$ produces the resolvent series with the stated recursion.

## Worked example

Take $K\equiv1$ on $[0,x]$ and any $f$.

**Step 1.** $K_2(x,s)=\int_s^x1\cdot1\,du=x-s$.

**Step 2.** $K_3(x,s)=\int_s^x1\cdot(u-s)du=\frac{(x-s)^2}{2}$, and in general $K_n=\frac{(x-s)^{n-1}}{(n-1)!}$.

**Step 3.** So $R=\sum_{n\ge1}\lambda^{n-1}\frac{(x-s)^{n-1}}{(n-1)!}=e^{\lambda(x-s)}$.

**Answer.** $y=f+\lambda\int_0^xe^{\lambda(x-s)}f(s)ds$.

**Check.** For $f=1$ the solution is $1+\lambda\int_0^xe^{\lambda(x-s)}ds=1+(e^{\lambda x}-1)=e^{\lambda x}$, which satisfies $y=1+\lambda\int_0^xy$ because $y'=\lambda y$.

### Common mistake

Using the Fredholm formula for a Volterra equation, which ignores that the upper limit depends on $x$ and overcounts the iterates.
