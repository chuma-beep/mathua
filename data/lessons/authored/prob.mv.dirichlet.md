# The Dirichlet distribution

The Dirichlet distribution lives on the simplex of positive weights summing to one. It is the conjugate prior for categorical probabilities.

## Density

With parameters \(\alpha_i>0\), the density is proportional to the product of the coordinates raised to \(\alpha_i-1\).

## Moments

The mean of coordinate \(i\) is \(\alpha_i/\alpha_0\) and its variance involves the total concentration \(\alpha_0\).

## Aggregation

Merging coordinates adds their parameters, which keeps the family Dirichlet.

To check your understanding, normalise the weights, divide by the total and merge two coordinates.

The Dirichlet is the natural distribution on proportions.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Dirichlet moments and aggregation)

Let \(X\sim\mathrm{Dirichlet}(\alpha_1,\dots,\alpha_K)\) with
\(\alpha_0=\sum_i\alpha_i\). Then
\[
\mathbb{E}[X_i]=\frac{\alpha_i}{\alpha_0},
\qquad
\operatorname{Var}(X_i)=\frac{\alpha_i(\alpha_0-\alpha_i)}{\alpha_0^2(\alpha_0+1)}.
\]
Moreover, if components are merged, the sum follows a Dirichlet law with the
corresponding parameters added: for \(i\ne j\),
\[
(X_1,\dots,X_i+X_j,\dots)\sim
\mathrm{Dirichlet}(\alpha_1,\dots,\alpha_i+\alpha_j,\dots).
\]

## Proof

The marginal of \(X_i\) is Beta\((\alpha_i,\alpha_0-\alpha_i)\). This follows
from the density
\[
f(x)=\frac{\Gamma(\alpha_0)}{\prod_i\Gamma(\alpha_i)}
\prod_i x_i^{\alpha_i-1}
\]
on the simplex: integrate out the other coordinates and the remaining kernel is
\(x_i^{\alpha_i-1}(1-x_i)^{\alpha_0-\alpha_i-1}\). The Beta mean
\(\alpha_i/\alpha_0\) and variance
\(\alpha_i(\alpha_0-\alpha_i)/(\alpha_0^2(\alpha_0+1))\) give the stated moments.
For aggregation, group the coordinates into two blocks with sums of parameters
\(A\) and \(\alpha_0-A\). The block sum has the Beta\((A,\alpha_0-A)\) law, and
conditioning the remaining coordinates on the block sum gives a Dirichlet with the
merged parameter, which is the aggregation property.

## Worked example

Take \(\alpha=(1,1,1)\), the uniform law on the two-dimensional simplex. Then
\(\alpha_0=3\), so each mean is \(1/3\), and
\[
\operatorname{Var}(X_i)=\frac{1\cdot(3-1)}{3^2\cdot4}=\frac{2}{36}=\frac1{18}=0.055556.
\]
Merging the last two components gives a Dirichlet\((1,2)\) law, whose first
coordinate has mean \(1/3\) and variance \(1\cdot2/(9\cdot3)=2/27=0.074074\).

**Answer.** Mean \(1/3\) per coordinate and variance \(1/18=0.05556\).

**Check.** \(2/36=1/18=0.055556\); for the merged law, \(2/(9\cdot3)=2/27=0.074074\).

### Common mistake

The Dirichlet coordinates are not independent, so their variances do not add
to the variance of the whole. They are constrained to sum to 1, which forces a
negative covariance between any two coordinates:
\(\operatorname{Cov}(X_i,X_j)=-\alpha_i\alpha_j/(\alpha_0^2(\alpha_0+1))\).
Treating the components as separate Beta variables ignores that constraint.
