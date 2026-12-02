# Polynomial kernels

A polynomial kernel raises an affine combination of the inner product to a power. It corresponds to a finite feature space of monomials up to a fixed degree.

## The formula

The kernel is \((x\cdot y+c)^d\) with degree \(d\) and offset \(c\). The offset adds monomials of lower degree.

## The feature count

Homogeneous monomials of degree \(d\) in \(n\) variables number \(\binom{n+d-1}{d}\). The full polynomial space adds the lower degrees.

## The degree

A higher degree widens the hypothesis class. The cost grows with the number of monomials, so degree is a capacity control.

To check your understanding, evaluate the kernel, count homogeneous monomials and raise the degree.

A polynomial kernel makes the inner product compute a monomial expansion implicitly.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the polynomial kernel encodes feature interactions)

$k(x,y)=(x\cdot y+c)^d$ expands into all monomials of degree at most $d$ with binomial coefficients as weights; for $d=2$ in two dimensions the feature map is $(x_1^2,\sqrt2x_1x_2,x_2^2,\sqrt{2c}x_1,\sqrt{2c}x_2,c)$.

## Proof

Expand $(x\cdot y+c)^d$ by the multinomial theorem: every term is a product of powers of the coordinates of $x$ and $y$ with the same exponents, so it equals $\sum_\alpha\binom{d}{\alpha}c^{d-|\alpha|}x^\alpha y^\alpha$. Reading off the feature map gives the stated coordinates, whose inner product reproduces the kernel.

## Worked example

**Step 1.** $x=(1,0)$, $y=(0,1)$, $c=1$, $d=2$.
**Step 2.** $x\cdot y=0$, so $k=(0+1)^2=1$.
**Step 3.** The explicit feature map gives $\phi(x)=(1,0,0,1.414,0,1)$ and $\phi(y)=(0,0,1,0,1.414,1)$, whose inner product is $1$.

**Answer.** $k=1$, matching the explicit feature inner product.

**Check.** The cross term $\sqrt2x_1x_2$ is what lets the kernel represent interactions that a linear kernel cannot.

### Common mistake

using a large $d$ without rescaling the features; the kernel values then span many orders of magnitude and the Gram matrix becomes ill-conditioned.
