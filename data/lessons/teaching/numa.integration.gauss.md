# Gaussian Quadrature

**Gaussian quadrature:** choose both the nodes and the weights to make a rule with as few points as possible that is exact for polynomials of the highest possible degree.

## Choosing the nodes too

Newton-Cotes rules fix the nodes evenly and choose the weights, but Gaussian quadrature chooses the nodes as well. With n nodes there are two n free quantities, the positions and the weights, so the rule can be made exact for polynomials up to degree two n minus one. Two points are therefore exact for cubics, and the nodes are the roots of the Legendre polynomial of that degree.

## Worked: two points on the standard interval

On the interval from minus one to one, two-point Gauss quadrature uses the nodes at plus and minus one over the square root of three, with equal weights. Because the nodes are symmetric, the estimate for an even power is twice the value at the positive node. For the fourth power that is twice one ninth, which is 0.222222, while the exact integral is two fifths.

## Why it is the most efficient

Gaussian quadrature achieves the highest possible degree of exactness for a given number of function evaluations, which makes it the rule of choice for smooth integrands. Its price is that the nodes and weights must be tabulated or computed, and the nodes lie strictly inside the interval, which is awkward when the integrand is only defined in part of it. Variants with a weight function handle integrals over infinite intervals.

## Theorem (Gauss-Legendre is exact to degree 2n-1)

The $n$-point Gauss-Legendre rule on $[-1,1]$,
$$\int_{-1}^1f\approx\sum_{i=1}^nw_if(x_i),$$
with $x_i$ the zeros of $P_n$ and $w_i=2/((1-x_i^2)P_n'(x_i)^2)$, is exact for every polynomial of degree at most $2n-1$.

## Proof

Let $q$ be the degree-$(n-1)$ interpolant of $f$ at the $n$ nodes and write $f=q+rP_n$ with $r$ of degree at most $n-1$. The rule integrates $q$ exactly by construction, and $\int rP_n=0$ because $r$ is orthogonal to $P_n$ and orthogonal polynomials of lower degree integrate against $P_n$ to zero; hence the rule is exact for degree $2n-1$. No rule with $n$ nodes can exceed that, since $f=P_n^2$ has degree $2n$ and positive integral while every $n$-point rule gives zero.

## Worked example

**Step 1.** For $n=2$ the nodes are $\pm1/\sqrt3=\pm0.57735$ and both weights equal 1.
**Step 2.** Approximate $\int_{-1}^1e^x\,dx=2.35040$: the rule gives $e^{-0.57735}+e^{0.57735}=0.56146+1.78127=2.34270$.
**Step 3.** The error is $-0.00771$, while the two-panel trapezoid errs by $+0.02675$.

**Answer.** $2.34270$ with error $-0.00771$, three times better than the trapezoid with the same node count.

**Check.** The rule is exact on $x^2$ and $x^3$: $\int_{-1}^1x^2=2/3$ and the rule gives $2(1/3)=2/3$.

### Common mistake

using equally spaced nodes with Gauss weights, which destroys both the exactness and the convergence order.
