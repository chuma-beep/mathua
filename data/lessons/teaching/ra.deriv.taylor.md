# Taylor's Theorem

**Taylor's theorem:** a sufficiently differentiable function equals its Taylor polynomial plus a remainder, so the polynomial approximates the function with a quantified error.

## The polynomial and the remainder

Taylor's theorem writes a function as its Taylor polynomial of degree n at a point plus a remainder. The polynomial matches the value and the first n derivatives at the point, so it hugs the function there. The remainder measures the error away from the point, and the Lagrange form of the remainder is the next derivative evaluated at some intermediate point, divided by the factorial of n plus one, times the distance raised to n plus one. The theorem is therefore an exact identity, not merely an expansion.

## Taylor series and its convergence

When the remainder tends to zero as the degree grows, the Taylor polynomials converge to the function and the Taylor series is valid. For the exponential, the sine and the cosine the remainder tends to zero everywhere, so the series represent the functions on the whole line. For other functions the remainder may fail to tend to zero, and then the Taylor series converges to something other than the function, or fails to converge at all away from the point. Convergence of the series must always be justified by the remainder.

## Worked: a coefficient

The coefficient of the n-th power in the Taylor series of a function at a point is the n-th derivative there divided by n factorial. For the exponential with a scale factor, the n-th derivative at zero is the scale raised to n, so the coefficient of the cube is the cube of the scale divided by six. Reading a coefficient is therefore a matter of evaluating a single derivative and dividing by a factorial, which is exactly what the definition of the Taylor polynomial prescribes.

## Theorem (Taylor's theorem with Lagrange remainder)

Let $f$ be $n+1$ times differentiable on an interval containing $a$ and $x$. Then
$f(x) = \sum_{k=0}^{n}\frac{f^{(k)}(a)}{k!}(x-a)^k + \frac{f^{(n+1)}(c)}{(n+1)!}(x-a)^{n+1}$
for some $c$ between $a$ and $x$.

## Proof

Fix $x \ne a$ and let $P_n$ be the Taylor polynomial, with $R = f(x) - P_n(x)$. Define $h(t) = f(x) - \sum_{k=0}^{n}\frac{f^{(k)}(t)}{k!}(x-t)^k - R\frac{(x-t)^{n+1}}{(x-a)^{n+1}}$. Then $h(a) = 0$ by the definition of $R$ and $h(x) = 0$ because every remaining term vanishes at $t = x$. Rolle applied $n+1$ times produces $c$ with $h^{(n+1)}(c) = 0$, and computing $h^{(n+1)}(t) = -f^{(n+1)}(t) + R\frac{(n+1)!}{(x-a)^{n+1}}$ gives the remainder formula.

## Worked example

Approximate $e^{0.1}$ with the second-order Taylor polynomial at $0$ and bound the error.

**Step 1.** $e^t \approx 1 + t + t^2/2$ at $t = 0.1$ gives $1.105$.

**Step 2.** The remainder is $\frac{e^c}{6}(0.1)^3$ for some $c \in (0, 0.1)$, at most $\frac{e^{0.1}}{6}\cdot 10^{-3} \approx 1.84\times 10^{-4}$.

**Step 3.** The true value is $1.1051709\ldots$

**Answer.** The approximation $1.105$ is within $2\times10^{-4}$ of the true value.

**Check.** The observed error is $1.709\times10^{-4}$, inside the bound, and the bound used $e^{0.1} < e^{1} < 3$ for a cruder estimate of $5\times10^{-4}$.

### Counterexample

Smoothness does not give convergence of the Taylor series. The function $f(x) = e^{-1/x^2}$ for $x \ne 0$ and $f(0) = 0$ has every derivative equal to $0$ at the origin, so its Taylor series is identically zero, yet $f(x) > 0$ for $x \ne 0$. The remainder formula holds for each $n$ with some $c_n$, but those points do not cooperate as $n \to \infty$, so the series converges to the wrong function.
