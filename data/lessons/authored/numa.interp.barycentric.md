# Barycentric interpolation

Barycentric interpolation writes the interpolating polynomial as a weighted average of the data values. The weights depend only on the nodes.

## Barycentric weights

For nodes \(x_i\), the barycentric weight is \(w_i=1/\prod_{j\ne i}(x_i-x_j)\). For equally spaced nodes, its absolute denominator is \(i!(n-i)!\).

The weights encode the geometry of the nodes. Changing the data values does not change the weights.

Only the ratios of the weights matter, so a common scale factor can be discarded.

## Evaluating at a node

At a node \(x_k\), the interpolant equals the data value \(y_k\). The barycentric formula avoids a division by zero by taking the limit.

Between nodes the interpolant is a weighted average of all data values. Near a node, that node’s weight dominates.

The barycentric form is stable to evaluate because it does not form the polynomial coefficients.

## Degree and node count

A polynomial of degree \(n\) has \(n+1\) coefficients, so it needs \(n+1\) distinct nodes to be determined uniquely.

More nodes do not always mean a better approximation. High-degree interpolation on equally spaced nodes can oscillate.

Barycentric interpolation is a way to evaluate the polynomial, not a cure for a bad node distribution.

## Theorem (barycentric form is stable and updatable)

With weights $w_i=1/\prod_{j\neq i}(x_i-x_j)$,
$$p(x)=\frac{\sum_i\frac{w_i}{x-x_i}y_i}{\sum_i\frac{w_i}{x-x_i}},$$
and adding a node costs $O(n)$ work.

## Proof

Multiply the Lagrange form by $\prod_j(x-x_j)/\prod_j(x-x_j)$: the $i$-th term becomes $y_iw_i\prod_{j\neq i}(x-x_j)$, which is $y_iw_i/(x-x_i)$ times the full product. The denominator is the same expression with every $y_i$ replaced by 1, so the quotient is the interpolant. A new node only rescales each old weight by $1/(x_i-x_{\text{new}})$, which is $O(n)$ arithmetic.

## Worked example

**Step 1.** Nodes $0,1,2$: weights $w_0=1/2$, $w_1=-1$, $w_2=1/2$.
**Step 2.** At $x=0.5$: $w_0/(x)=1$, $w_1/(x-1)=-2$, $w_2/(x-2)=-1/3$.
**Step 3.** With values $1,3,2$: numerator $1-6-2/3=-5.6667$, denominator $1-2-1/3=-1.3333$.

**Answer.** $p(0.5)=4.25$, matching $-\frac32(0.25)+\frac72(0.5)+1=4.25$.

**Check.** The two forms agree, which is the content of the identity.

### Common mistake

using the weights without normalising, which gives a polynomial scaled by the product and wrong at every point except the nodes.
