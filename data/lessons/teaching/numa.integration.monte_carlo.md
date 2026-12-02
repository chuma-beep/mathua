# Monte Carlo Integration

## Random Samples

Monte Carlo integration estimates an average value by sampling points at random. The integral is approximated by the sample mean multiplied by the volume of the region.

The method does not require a grid or a smooth integrand. It only needs the ability to evaluate the function at arbitrary points and to draw uniform samples.

The estimate is unbiased, so its expected value equals the true integral for any number of samples. The error is measured by the standard deviation of the estimator.

## Variance and Error

The standard error of the estimate is the standard deviation of the integrand divided by the square root of the sample count. Quadrupling the samples halves the error.

This rate is slower than the high-order convergence of Gaussian quadrature in one dimension. In high dimensions, however, the cost of a grid grows exponentially while Monte Carlo stays polynomial.

The error estimate is itself random. A confidence interval is formed from the sample variance, which gives a practical way to report the accuracy of the result.

## Variance Reduction

Importance sampling draws points from a distribution that concentrates where the integrand is large. The samples are reweighted so the estimate remains unbiased.

Antithetic sampling pairs each draw with its mirror image. If the integrand is monotone, the pair averages away part of the fluctuation.

Control variates subtract a function with a known integral and add its exact value back. A well-chosen control can reduce the variance by a large factor at almost no extra cost.

## Theorem (Monte Carlo error falls like the square root of the sample count)

For $I=\int_\Omega f$ estimated by $\hat I=\frac{V}{N}\sum f(X_i)$ with $X_i$ uniform,
$$E[\hat I]=I,\qquad \mathrm{sd}(\hat I)=\frac{V\,\sigma_f}{\sqrt N},$$
so four times the samples halve the error, independent of dimension.

## Proof

Each $f(X_i)$ has mean $I/V$ and variance $\sigma_f^2$, so the average is unbiased and its variance is $\sigma_f^2/N$ by independence. The volume factor multiplies the standard deviation linearly. The rate $N^{-1/2}$ comes from the central limit theorem and does not involve the dimension, which is why the method competes in high dimensions where grid rules cost exponentially.

## Worked example

**Step 1.** Estimate $\int_0^1e^x\,dx$ with $N=10^4$ uniform samples; the integrand has mean $1.71828$ and standard deviation about $0.49$.
**Step 2.** The standard error is $0.49/100=0.0049$.
**Step 3.** Four times the samples give $0.00245$.

**Answer.** standard error $0.0049$ at $N=10^4$, halving only at $N=4\times10^4$.

**Check.** A typical run lands within $0.01$ of $1.71828$, consistent with two standard errors.

### Common mistake

expecting the accuracy of a quadrature rule; Monte Carlo converges slowly in one dimension and only wins when the dimension is high.
