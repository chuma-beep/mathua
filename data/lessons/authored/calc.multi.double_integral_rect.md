# Double integrals over a rectangle

## Iterating the integral

An integral over a rectangle is computed as two ordinary integrals, one inside the other:

\[\int_0^a\!\int_0^b f(x,y)\,dy\,dx.\]

The inner integral treats \(x\) as a constant and produces a function of \(x\); the outer one then integrates that over the remaining interval.

## Choosing the order

For \(f(x, y) = x + y\) over \([0,a] \times [0,b]\), integrating in \(y\) first gives \(bx + b^2/2\), and integrating that in \(x\) gives \(ab(a+b)/2\). At \(a = 4\) and \(b = 3\) the value is \(4 \cdot 3 \cdot 7/2 = 42\).

Fubini's theorem says the order does not matter when the function is continuous on the rectangle, so the order is chosen for convenience rather than correctness. One order is often far easier, and for a function that separates as \(g(x)h(y)\) the two integrals can be done independently.

## What the value means

When the integrand is 1, the double integral is the area of the region. For a general integrand, it is the volume under the surface and above the rectangle, which is the same interpretation the single integral has as an area under a curve one dimension down.

## Theorem (Fubini on a rectangle)

If $f$ is continuous on the closed rectangle $R=[a,b]\times[c,d]$, then
$$\iint_R f\,dA=\int_a^b\!\!\int_c^d f(x,y)\,dy\,dx=\int_c^d\!\!\int_a^b f(x,y)\,dx\,dy,$$
and both iterated integrals exist.

## Proof

Continuity on a closed bounded rectangle makes $f$ uniformly continuous, so for every $\varepsilon>0$ there is $\delta>0$ with $|f(P)-f(Q)|<\varepsilon$ whenever $\|P-Q\|<\delta$. Partition $[a,b]$ and $[c,d]$ into subintervals of length below $\delta/\sqrt2$. On each subrectangle $R_{ij}$ the oscillation of $f$ is below $\varepsilon$, so the upper and lower Darboux sums differ by at most $\varepsilon\cdot\text{area}(R)$. Hence $f$ is Riemann integrable over $R$. Fubini's conclusion then follows by comparing the double integral with the iterated integral built from the same partition: the inner integral over $y$ differs from the Riemann sum in the $y$-direction by at most $\varepsilon(d-c)$, and integrating that bound over $x$ gives an error of at most $\varepsilon\,\text{area}(R)$. Since $\varepsilon$ was arbitrary, the two agree.

## Worked example

Compute $\iint_R (x+2y)\,dA$ over $R=[0,1]\times[0,2]$.

**Step 1.** Integrate in $y$ first:
$$\int_0^2 (x+2y)\,dy=\Big[xy+y^2\Big]_{0}^{2}=2x+4.$$

**Step 2.** Integrate the result in $x$:
$$\int_0^1 (2x+4)\,dx=\Big[x^2+4x\Big]_0^1=5.$$

**Answer.** $\iint_R (x+2y)\,dA=5$.

**Check.** Reverse the order. The inner integral is $\int_0^1(x+2y)\,dx=\tfrac12+2y$, and $\int_0^2(\tfrac12+2y)\,dy=1+4=5$. The two orders agree, as Fubini requires.

### Common mistake

Treating $x$ as a constant *after* the inner integration. In Step 1 the variable $y$ is eliminated; if the outer integral still contains $y$, the order was applied inconsistently.
