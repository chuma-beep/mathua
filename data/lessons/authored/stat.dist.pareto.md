# The Pareto distribution

A Pareto distribution describes a positive quantity whose tail decays as a power of the value, so a small share of cases can hold a large share of the total.

## The tail index

The survival function is \(S(x) = (x_m/x)^\alpha\) for x at least the minimum \(x_m\), with tail index \(\alpha\). Small values of \(\alpha\) mean heavy tails. With \(x_m\) of 1000 and \(\alpha\) of 2, survival beyond 2000 is \((1/2)^2 = 0.25\), so a quarter of the cases exceed twice the minimum.

## The mean

The mean is \(\alpha x_m/(\alpha-1)\); it exists only when \(\alpha\) exceeds 1. With \(\alpha\) of 2 and \(x_m\) of 1000 the mean is 2000, twice the minimum. As \(\alpha\) approaches 1 the mean grows without bound; at or below 1 there is no finite mean at all. Near that boundary the sample mean wanders without settling.

## A worked example

Suppose incomes above 20,000 follow a Pareto tail with \(\alpha=1.5\). The mean of the tail is \(1.5 \times 20000/0.5 = 60000\). The share held by those above 80,000 is \(4^{1-1.5} = 4^{-0.5} = 0.5\), so half of the tail's income sits with the top quarter.

A power-law tail is a statement about relative proportions; it stays true when the units change.

## Worked example

Incomes above 500 follow a Pareto tail with shape \(\alpha=3\). Find the mean of the tail, the probability that an income exceeds 1000 and the share of the tail's total income held by those above 1000.

1. The mean is
\[
\frac{\alpha x_m}{\alpha-1}=\frac{3\cdot500}{2}=750.
\]
2. The survival probability beyond 1000 is
\[
\left(\frac{500}{1000}\right)^3=\frac18=0.125.
\]
3. The share of total income held by those above 1000 is
\[
\left(\frac{1000}{500}\right)^{1-\alpha}=2^{-2}=\frac14.
\]
So an eighth of the cases hold a quarter of the total.

## Derivation

The survival function is \(S(x)=(x_m/x)^\alpha\) for \(x\ge x_m\), obtained by integrating the density \(\alpha x_m^\alpha x^{-\alpha-1}\). The mean is
\[
E[X]=\int_{x_m}^{\infty}x\,\alpha x_m^\alpha x^{-\alpha-1}dx
=\alpha x_m^\alpha\int_{x_m}^{\infty}x^{-\alpha}dx
=\frac{\alpha x_m}{\alpha-1},
\]
which converges exactly when \(\alpha>1\). The conditional mean above a threshold \(y\) is \(\alpha y/(\alpha-1)\), so it grows in proportion to the threshold: the richer the group, the larger its average. The share of total income above \(y\) follows from the same integral,
\[
\frac{\int_y^\infty x f(x)dx}{\int_{x_m}^\infty x f(x)dx}=\left(\frac{y}{x_m}\right)^{1-\alpha},
\]
which for \(\alpha=3\) decays as the inverse square of the threshold.

### Common mistake

For \(\alpha\le1\) the mean is infinite, and for \(\alpha\le2\) the variance is infinite. Reporting a sample mean in those regimes is misleading, because the sample mean does not settle as the sample grows.
