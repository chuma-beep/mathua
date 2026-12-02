# Lagrange Interpolation

**Lagrange interpolation:** the unique polynomial of degree at most n through n plus one points, written as a weighted sum of basis polynomials that are one at their own node and zero at the others.

## Building the basis

Each Lagrange basis polynomial is constructed to be one at its own node and zero at all the others, so it can be built from the products of the distances to the other nodes. Weighting each node value by its basis polynomial and adding gives a polynomial that passes through every point. The construction is unique for a given set of nodes.

## Worked: three points

Through the points at nought, one and two, the interpolant is the quadratic that matches the three values. Each basis polynomial is a product of two linear factors divided by the corresponding constant, and the interpolated value at any query point is the weighted sum. For equally spaced nodes the weights follow a simple pattern.

## Strengths and costs

Lagrange interpolation is elegant and needs no preliminary computation of differences, which makes it easy to use for a single evaluation. Its weakness is that adding a new node forces all the basis polynomials to be rebuilt from scratch. That cost is why the Newton form is preferred when nodes are added one at a time.

## Theorem (the interpolating polynomial is unique)

Given $n+1$ distinct nodes $x_0,\dots,x_n$ and values $y_i$, there is exactly one polynomial $p$ of degree at most $n$ with $p(x_i)=y_i$, namely
$$p(x)=\sum_{i=0}^{n}y_i\prod_{j\neq i}\frac{x-x_j}{x_i-x_j}.$$

## Proof

Each basis polynomial $\ell_i$ is 1 at $x_i$ and 0 at every other node, so the sum takes the value $y_i$ at $x_i$. For uniqueness, the difference of two interpolants of degree at most $n$ has $n+1$ distinct zeros but degree at most $n$, so it is the zero polynomial.

## Worked example

**Step 1.** Nodes $0,1,2$ with values $1,3,2$.
**Step 2.** $\ell_0=\frac{(x-1)(x-2)}{2}$, $\ell_1=-x(x-2)$, $\ell_2=\frac{x(x-1)}{2}$.
**Step 3.** $p(x)=1\cdot\ell_0+3\ell_1+2\ell_2$, which expands to $-1.5x^2+3.5x+1$.

**Answer.** $p(x)=-\frac32x^2+\frac72x+1$.

**Check.** $p(0)=1$, $p(1)=-1.5+3.5+1=3$, $p(2)=-6+7+1=2$, all matching.

### Common mistake

computing the coefficients by solving a linear system and forgetting that the answer must also reproduce the values, so sign errors survive.
