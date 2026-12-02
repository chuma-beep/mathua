# Skewness and Kurtosis

This lesson develops the definition, the main calculation and the interpretation of the idea.

## Third and fourth moments

The mean and variance describe location and spread. Skewness uses the third central moment and kurtosis uses the fourth:

$$\mu_3=E[(X-\mu)^3],\qquad \mu_4=E[(X-\mu)^4].$$

Dividing by the correct power of the standard deviation makes each one scale-free. Standardised skewness is $\mu_3/\sigma^3$, and standardised kurtosis is $\mu_4/\sigma^4$.

A symmetric distribution has skewness zero. A long right tail gives positive skewness and a long left tail gives negative skewness.

## Reading skewness

When a distribution is right-skewed, the mean is usually larger than the median because the tail pulls the average upward. Income, city sizes and waiting times are common examples. When it is left-skewed, the mean is usually smaller than the median.

Skewness is a property of the distribution, not of a single sample. A sample estimate can be noisy, especially when the sample is small or the tail is heavy, so a histogram and a box plot should accompany any single number.

## Excess kurtosis

Kurtosis measures how much probability sits in the tails relative to a normal distribution. The normal distribution has standardised kurtosis 3, so excess kurtosis subtracts 3 and gives zero for a normal.

A positive excess kurtosis means heavier tails and a sharper peak than the normal. A negative value means lighter tails and a flatter shape. The uniform distribution has negative excess kurtosis, while the exponential distribution has positive excess kurtosis.

## Theorem (Pearson inequality)

Let \(X\) have finite fourth moment, let
\(\gamma_1=\mu_3/\sigma^3\) be its skewness and let
\(\gamma_2=\mu_4/\sigma^4-3\) be its excess kurtosis. Then
\[
\gamma_2\ge\gamma_1^2-2,
\]
equivalently \(\mu_4/\sigma^4\ge\gamma_1^2+1\). Equality holds for every Bernoulli
law.

## Proof

Standardise to \(Z=(X-\mu)/\sigma\), so that \(\mathbb{E}[Z]=0\),
\(\mathbb{E}[Z^2]=1\), \(\mathbb{E}[Z^3]=\gamma_1\) and
\(\mathbb{E}[Z^4]=\gamma_2+3\). For real \(a,b\),
\[
0\le\mathbb{E}[(Z^2+aZ+b)^2]
=\mathbb{E}[Z^4]+a^2+b^2+2a\gamma_1+2b,
\]
because the left side is the expectation of a square. Minimise the right side over
\(a\) and \(b\): the quadratic \(a^2+2a\gamma_1\) has minimum \(-\gamma_1^2\) at
\(a=-\gamma_1\), and \(b^2+2b\) has minimum \(-1\) at \(b=-1\). Therefore
\[
0\le \mathbb{E}[Z^4]-\gamma_1^2-1,
\]
which is \(\gamma_2+3-\gamma_1^2-1\ge0\), as claimed. For a Bernoulli law
\(Z\) takes only two values, so \(Z^2+aZ+b=0\) can be solved exactly and the bound
is attained.

## Worked example

Let \(X\) be Bernoulli with success probability \(p=0.2\). Then \(\mu=0.2\),
\(\sigma^2=0.16\), and
\[
\mu_3=0.2(0.8)^3+0.8(-0.2)^3=0.1024-0.0064=0.096,
\]
so \(\gamma_1=0.096/0.064=1.5\). Also
\[
\mu_4=0.2(0.8)^4+0.8(0.2)^4=0.08192+0.00128=0.0832,
\]
so \(\mu_4/\sigma^4=0.0832/0.0256=3.25\) and \(\gamma_2=0.25\).

**Answer.** \(\gamma_1=1.5\) and \(\gamma_2=0.25\), which equals
\(\gamma_1^2-2=2.25-2=0.25\), so the bound is attained.

**Check.** \(\sigma^4=0.16^2=0.0256\), \(0.0832/0.0256=3.25\), and \(3.25-3=0.25\).
The skewness is \(0.096/0.4^3=0.096/0.064=1.5\).

### Common mistake

Kurtosis is not a measure of peakedness. Excess kurtosis compares the fourth
standardised moment with that of the normal law; a distribution can be sharply
peaked and still have negative excess kurtosis, as the Bernoulli law with
\(\gamma_2=-2\) shows. The quantity is driven by tail mass, and the peak is a
by-product of the shape, not its definition.
