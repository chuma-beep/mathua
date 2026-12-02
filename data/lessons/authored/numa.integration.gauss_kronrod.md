# Gauss-Kronrod quadrature

A Gauss-Kronrod pair adds nodes to a Gauss rule so the same evaluations also give an error estimate.

## The embedded pair

A 7-15 Gauss-Kronrod rule uses 15 nodes. Seven of them are the original Gauss nodes.

The 15-node Kronrod rule gives a high-order estimate, while the 7-node subset gives a lower-order estimate.

The two estimates bracket the true integral closely when the function is smooth.

## The error estimate

The difference between the Kronrod and Gauss estimates estimates the quadrature error. A large difference signals that the interval needs refinement.

The two rules share function values, so the error estimate costs only the eight new Kronrod evaluations.

The estimate is not a rigorous bound, but it is a reliable practical indicator.

## Composite cost

With \(n\) panels, each panel uses 15 evaluations, so the total is \(15n\). Panels do not share nodes unless they meet at an endpoint.

Adaptive quadrature uses the error estimate to split only the panels that need it.

The cost per panel is higher than for Simpson’s rule, but the error estimate comes for free.

## Theorem (Gauss-Kronrod pairs give an error estimate for free)

A $(2n+1)$-point Kronrod rule reuses the $n$ Gauss nodes, adds $n+1$ new ones, and has degree $3n+1$; the difference between the Kronrod and Gauss values estimates the error, and the pair is what adaptive quadrature routines use.

## Proof

The Kronrod nodes and weights are chosen so that the rule is exact to degree $3n+1$ while keeping the Gauss nodes fixed; this is possible because the extra $n+1$ nodes and $n+1$ weights give exactly enough parameters to satisfy the additional moment conditions. Since $K-G$ is a quadrature formula that vanishes on all polynomials up to degree $2n-1$, its value is a functional of the higher derivatives, hence a usable error indicator.

## Worked example

**Step 1.** For $n=2$ the Gauss value on $\int_{-1}^1e^x$ is $2.342696$.
**Step 2.** The five-point Kronrod value is $2.350402$.
**Step 3.** The difference $0.007706$ estimates the Gauss error, whose true value is $0.007706$ as well.

**Answer.** estimate $0.007706$ against a true Gauss error $0.007706$.

**Check.** The estimate is accurate to the digits quoted, so an adaptive routine comparing it with the tolerance decides correctly.

### Common mistake

reporting the Kronrod value while quoting the Gauss error; the pair must be used together, the higher rule providing the estimate.
