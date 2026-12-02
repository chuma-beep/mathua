# The Interpolation Error

**Interpolation error:** the difference between a function and its interpolating polynomial, proportional to the product of the distances to the nodes and to the next derivative of the function.

## The error formula

The error at a point is the product of the distances from that point to every node, times the value of the (n+1)-th derivative at some unknown point inside the interval, divided by a factorial. The node product vanishes at the nodes, so the interpolant matches the function exactly there, and it grows between the nodes, where the error lives.

## Worked: the node product

With equally spaced nodes at nought, one and two, the node product at a point between one and two is small, because the point is close to two nodes. Near the midpoint of a gap the product is largest. This is the shape of the error curve and the reason more nodes do not always help at the ends.

## Runge's phenomenon

Adding equally spaced nodes can make the interpolant oscillate wildly near the ends of the interval even when the function is smooth. The higher derivatives grow faster than the node product shrinks, so the maximum error diverges. Choosing the nodes differently, or giving up the single polynomial for splines, is the remedy.

## Theorem (the interpolation error formula)

If $f$ is $n+1$ times differentiable on the interval containing the nodes and $x$, then
$$f(x)-p(x)=\frac{f^{(n+1)}(\xi)}{(n+1)!}\prod_{i=0}^{n}(x-x_i)$$
for some $\xi$ in that interval.

## Proof

Fix $x$ not a node and let $g(t)=f(t)-p(t)-K\prod(t-x_i)$, choosing $K$ so that $g(x)=0$. Then $g$ vanishes at the $n+1$ nodes and at $x$, so Rolle's theorem gives $n+2$ points where $g'$ vanishes, then $n+1$ where $g''$ vanishes, and so on until one point $\xi$ with $g^{(n+1)}(\xi)=0$. Since $p$ has degree at most $n$ its $(n+1)$-st derivative vanishes, leaving $f^{(n+1)}(\xi)=K(n+1)!$.

## Worked example

**Step 1.** Interpolate $e^x$ at $0$ and $1$ linearly, evaluate at $0.5$.
**Step 2.** $p(0.5)=0.5(1+e)=1.8591$, and $e^{0.5}=1.6487$.
**Step 3.** The error is $0.2104$, while the bound is $\frac{e^{1}}{2}\cdot0.25=0.3398$.

**Answer.** error $0.2104$, inside the bound $0.3398$.

**Check.** The exact value $1.6487$ lies between $p(0.5)$ and the bound, as the formula requires.

### Common mistake

using the bound at the midpoint when the maximum of the derivative is taken over a larger interval, which understates the error.
