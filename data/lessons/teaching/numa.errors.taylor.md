# Taylor Truncation Error

**Truncation error:** the error a method makes by replacing an exact limiting process with a finite approximation, and it behaves like the next term left out of a Taylor expansion.

## Cutting a series short

Numerical methods approximate a limit, a derivative or an integral by finitely many operations, and the Taylor expansion shows the size of the term left behind. A method is of order n when its local error behaves like the step raised to the power n plus one. The truncation error is distinct from roundoff, which comes from finite precision rather than from the mathematics.

## Worked: halving the step

A second-order method has a global error proportional to the square of the step, so halving the step reduces the error by a factor of four. Doubling the accuracy therefore needs a quarter of the error, not half, and the ratio of successive errors is a quick diagnostic of the order. Fourth-order methods improve by a factor of sixteen per halving.

## Truncation versus roundoff

Making the step smaller reduces truncation error but increases the number of operations and hence the accumulated roundoff. The total error therefore has a minimum at some intermediate step, beyond which roundoff dominates. Choosing a step is a trade between the two, and neither can be driven to zero on its own.

## Theorem (truncation error of a Taylor approximation)

If $f$ is $n+1$ times differentiable on an interval containing $a$ and $x$, then
$$f(x)=\sum_{k=0}^{n}\frac{f^{(k)}(a)}{k!}(x-a)^k+\frac{f^{(n+1)}(\xi)}{(n+1)!}(x-a)^{n+1}$$
for some $\xi$ between $a$ and $x$; the last term is the truncation error.

## Proof

Apply the mean value theorem to the remainder function $R(t)=f(t)-\sum_{k\le n}f^{(k)}(a)(t-a)^k/k!$, which vanishes to order $n$ at $a$ together with its first $n$ derivatives. Repeated Rolle's theorem produces a point $\xi$ where $R^{(n+1)}$ vanishes, and $R^{(n+1)}=f^{(n+1)}$, giving the stated form.

## Worked example

Approximate $e^{0.1}$ by $1+x+x^2/2$.
**Step 1.** $1+0.1+0.005=1.105$.
**Step 2.** The next term is $x^3/6=1.6667\times10^{-4}$, so the error should be at most that with $\xi\le0.1$, that is $e^{0.1}x^3/6=1.84\times10^{-4}$.
**Step 3.** The true value $1.1051702$ differs from $1.105$ by $1.70\times10^{-4}$.

**Answer.** error $1.70\times10^{-4}$, within the $1.84\times10^{-4}$ bound.

**Check.** Adding the cubic term gives $1.1051667$, error $3.5\times10^{-6}$, smaller by the factor $x/4$.

### Common mistake

Quoting the next omitted term's value at $a$ while the true error is evaluated at $\xi$; the bound needs the maximum of the derivative over the interval.
