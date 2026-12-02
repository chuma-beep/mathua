# The Cauchy distribution

The Cauchy distribution has density \(1/(\pi(1+x^2))\) centred at its median and no finite mean, so its tails are heavy enough to defeat averaging.

## Heavy tails

The density decays like \(1/x^2\), far slower than the normal's \(\exp(-x^2/2)\). The probability of a value beyond 100 is about 0.0064, so about 6 observations in 1000 land more than 100 units from the centre. No finite mean exists because the integral of \(x f(x)\) diverges.

## The quartiles

The distribution function is \(F(x) = 1/2 + \arctan(x)/\pi\), so the median is 0 and the quartiles solve \(\arctan(x) = \pm \pi/4\), giving \(x = \pm 1\). The interquartile range is therefore 2 for the standard Cauchy, however the distribution is shifted, while the variance does not exist.

## A worked spread

Take 9 ordered observations: minus 8, minus 1, minus 0.4, minus 0.1, 0, 0.2, 0.5, 4 and 1000. The median is the fifth value, 0, whatever the extremes do, while the mean is about 111. A single draw of 1000 moves the mean by more than 100 and leaves the median unchanged.

Heavy tails are not a defect of the model, they are the model. A summary that assumes finite variance is the wrong tool; the mean is not a number worth reporting for such data.

## Worked example

For a standard Cauchy variable, find the probability of a value beyond 2 in absolute value, and show that the mean does not exist by examining the integral that would define it.

1. The distribution function is
\[
F(x)=\frac12+\frac{\arctan x}{\pi}.
\]
2. At \(x=2\), \(\arctan 2\approx1.10715\), so \(F(2)\approx0.5+0.35242=0.85242\).
3. By symmetry,
\[
P(|X|>2)=2\bigl(1-F(2)\bigr)\approx2(0.14758)=0.29516.
\]
So almost 30 percent of the mass lies beyond 2, compared with about 4.6 percent for a standard normal.
4. The candidate mean is
\[
\int_{-\infty}^{\infty}\frac{x}{\pi(1+x^2)}\,dx,
\]
and the positive part alone is
\[
\int_0^{\infty}\frac{x}{\pi(1+x^2)}\,dx=\frac{1}{2\pi}\lim_{R\to\infty}\ln(1+R^2)=\infty.
\]
The integral diverges, so the mean is undefined.

## Derivation

Differentiate the candidate distribution function:
\[
\frac{d}{dx}\left(\frac12+\frac{\arctan x}{\pi}\right)=\frac{1}{\pi(1+x^2)},
\]
which is the density, so \(F\) is correct and the tails behave like \(1/(\pi x)\). The mean requires absolute integrability, and on the positive side
\[
\int_0^\infty \frac{x}{1+x^2}\,dx=\frac12\ln(1+x^2)\Big|_0^\infty=\infty.
\]
Because the positive part diverges, no rearrangement of the integral can assign a finite value: the mean does not exist even though the distribution is symmetric and the Cauchy principal value of the integral is zero. The same argument applied to \(x^2\) shows the variance does not exist either. The median and the quartiles do exist, because they depend on the distribution function rather than on moments, and the median is 0 by symmetry.

### Common mistake

A symmetric density does not guarantee a mean. The principal value \(\lim_{R\to\infty}\int_{-R}^{R}x f(x)dx=0\) is not the mean, because the definition requires the two tails to converge separately. The law of large numbers also fails: the sample mean of Cauchy draws has the same Cauchy distribution as one draw, however large the sample.
