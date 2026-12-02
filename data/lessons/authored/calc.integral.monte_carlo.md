# Monte Carlo quadrature

Monte Carlo integration estimates an integral from random samples. It is useful when the integrand is complicated, high dimensional or known only through a simulation.

## The sample-mean estimator

For \(N\) uniform samples \(x_1,\dots,x_N\) on \([a,b]\), the estimate is
\[
\int_a^b f(x)\,dx\approx\frac{b-a}{N}\sum_{i=1}^{N}f(x_i).
\]
The factor \(b-a\) converts an average height into an area. The estimate is unbiased, so its expected value is the true integral.

The error decreases like \(1/\sqrt{N}\). Four times as many samples halve the error, which is slower than a good deterministic rule in one dimension and much better than a grid in high dimensions.

## Estimating pi

A classic application estimates \(\pi\). Sample points uniformly in the unit square and count how many fall inside the quarter circle \(x^2+y^2\le1\). If \(m\) of \(N\) points fall inside, the area of the quarter circle is approximately \(m/N\), and
\[
\pi\approx\frac{4m}{N}.
\]
The estimate is a sampled number, not an exact value. Reporting it to three decimal places is honest only when the sample size is stated.

Larger samples reduce the spread, but the result still depends on the particular random draw. Two runs with the same \(N\) can differ in the last digits.

## Standard error

The sample mean of the values \(f(x_i)\) has standard error
\[
\frac{s}{\sqrt{N}},
\]
where \(s\) is the sample standard deviation. This quantity measures the typical distance between the estimate and the true integral.

The formula explains the slow convergence. To gain one more decimal digit of accuracy, the sample size must grow by a factor of about one hundred.

## Worked example

Estimate $\int_0^1 e^x\,dx$ with four uniform samples at $0.1,0.35,0.6,0.9$.

The values are $1.105170$, $1.419068$, $1.822119$ and $2.459603$, whose sum is $6.805960$. The sample-mean estimate is

$$\frac{1-0}{4}(6.805960)=1.701490.$$

The true value is $e-1=1.718282$, so the error is $-0.016792$. Four samples give roughly two correct digits, which is the accuracy this sample size should deliver.

## Derivation

Let $U$ be uniform on $[a,b]$ and $Y=f(U)$. Then

$$E[Y]=\int_a^b f(x)\frac{dx}{b-a},$$

so $(b-a)E[Y]=\int_a^b f$. For independent samples $Y_i=f(U_i)$, linearity of expectation gives

$$E\left[\frac{b-a}{N}\sum_{i=1}^N Y_i\right]=\int_a^b f(x)\,dx,$$

which is unbiasedness. Independence gives the variance of the average as $\sigma^2/N$, where $\sigma^2=\operatorname{Var}(f(U))$, so the standard error is $\sigma/\sqrt N$. Estimating $\sigma$ by the sample standard deviation $s$ gives $s/\sqrt N$. The central limit theorem makes the error approximately normal with that scale, and Chebyshev alone guarantees that the error exceeds $k\sigma/\sqrt N$ with probability at most $1/k^2$. Halving the standard error therefore needs four times the samples, whatever the dimension.
