# The Runge phenomenon

The Runge phenomenon shows that high-degree interpolation on equally spaced nodes can oscillate violently near the endpoints.

## Equally spaced nodes

With \(n+1\) equally spaced nodes there are \(n\) subintervals. The nodes cluster near the center when measured against the endpoints.

The interpolation error depends on the node distribution, not only on the number of nodes.

The two endpoints are always included, and the interior spacing is uniform.

## Endpoint oscillations

For Runge’s function \(1/(1+25x^2)\), the interpolant develops large oscillations near \(x=\pm1\) as the degree grows.

The oscillations can grow even though the function is smooth. Adding more equally spaced nodes can make the maximum error worse.

The effect is not a roundoff error. It comes from the interpolation formula itself.

## Choosing better nodes

Chebyshev nodes cluster near the endpoints and control the oscillation. They make high-degree interpolation stable for smooth functions.

Piecewise interpolation with low-degree pieces is another remedy. It avoids a single high-degree polynomial.

The choice of nodes is a design decision, not an implementation detail.

## Theorem (equidistant nodes diverge near the ends)

For $f(x)=1/(1+25x^2)$ on $[-1,1]$, interpolation at $n+1$ equidistant nodes diverges as $n\to\infty$ for $|x|>0.726$, because the Lebesgue constant grows like $2^n/(n\log n)$ while the node polynomial is large near the endpoints.

## Proof

The error is bounded by the $(n+1)$-st derivative times the node polynomial over $(n+1)!$. For this $f$ the derivatives grow like $25^nn!$, so the factorial cancels and the bound is governed by $\max|\prod(x-x_i)|$ scaled by $25^n$. On equidistant nodes that product is exponentially large near the endpoints but small in the middle, which is exactly the observed pattern: convergence on $[-0.726,0.726]$, divergence outside.

## Worked example

**Step 1.** Ten equal subintervals on $[-1,1]$, so the nodes are $-1,-0.8,\dots,1$.
**Step 2.** At $x=0.95$ the node polynomial has magnitude $\left|\prod_k(1.95-0.2k)\right|=0.00845$.
**Step 3.** Near the middle, at $x=0.05$, the same product has magnitude $6.7\times10^{-5}$, about $126$ times smaller.

**Answer.** the node polynomial is $126$ times larger at $x=0.95$ than at $x=0.05$.

**Check.** That growth is what the derivatives of $1/(1+25x^2)$ multiply, so the error at the ends outgrows the factorial in the denominator and the interpolant diverges there.

### Common mistake

blaming the interpolant for the function and concluding interpolation never works; the cure is Chebyshev nodes, not a finer equidistant grid.
