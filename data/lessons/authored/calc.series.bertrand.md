# Bertrand's test

Bertrand's test refines Raabe's test at the boundary where the Raabe limit equals 1. It measures the next logarithmic correction to the ratio of consecutive terms.

## The Bertrand limit

For a series of positive terms define
\[
L=\lim_{n\to\infty}\ln n\left[n\left(1-\frac{a_{n+1}}{a_n}\right)-1\right].
\]
If \(L>1\) the series converges. If \(L<1\) it diverges. The test is designed for terms that shrink like \(1/n\) up to a slowly varying factor, which is where Raabe's test is silent.

The logarithmic factor turns a correction of size \(1/\ln n\) into a finite number. Without that factor the correction would vanish in the limit and carry no information.

## Logarithmic corrections

Take \(a_n=1/(n(\ln n)^p)\) with \(n\ge2\). Expanding the ratio gives
\[
\frac{a_{n+1}}{a_n}=1-\frac1n+\frac{p}{n\ln n}+O\left(\frac{1}{n^2}\right).
\]
After multiplying by \(n\) and subtracting 1, the remaining term is \(p/\ln n\). Multiplication by \(\ln n\) leaves \(p\), so \(L=p\).

This agrees with the known rule for the logarithmic p-series. The test converges for \(p>1\) and diverges for \(p\le1\).

## A constant factor

A constant multiplier in the term cancels from the ratio. If \(a_n=c/(n(\ln n)^p)\), the same expansion gives \(L=p\). The constant changes the size of every term and the value of the series, but it cannot change convergence.

When the logarithm appears in the numerator instead, the sign reverses. For \(a_n=(\ln n)^p/n\) the limit is \(-p\), which is below 1 for every positive \(p\) and correctly reports divergence.

## Worked example

Take \(a_n=1/(n(\ln n)^2)\) for \(n\ge 2\). The ratio is
\[
\frac{a_{n+1}}{a_n}=\frac{n}{n+1}\left(\frac{\ln n}{\ln(n+1)}\right)^2
=1-\frac1n-\frac{2}{n\ln n}+O\left(\frac{1}{n^2}\right).
\]
Then
\[
n\left(1-\frac{a_{n+1}}{a_n}\right)=1+\frac{2}{\ln n}+O\left(\frac1n\right),
\]
and
\[
L=\lim_{n\to\infty}\ln n\left[n\left(1-\frac{a_{n+1}}{a_n}\right)-1\right]=2.
\]
Since \(L=2>1\), Bertrand's test gives convergence. Cauchy condensation agrees: the condensed series is
\[
\sum_{k\ge 1}\frac{2^k}{2^k(k\ln 2)^2}=\frac{1}{(\ln 2)^2}\sum_{k\ge 1}\frac{1}{k^2},
\]
which converges.

## Derivation

Suppose the ratio has the form
\[
\frac{a_{n+1}}{a_n}=1-\frac1n-\frac{c}{n\ln n}+o\left(\frac{1}{n\ln n}\right).
\]
Then
\[
n\left(1-\frac{a_{n+1}}{a_n}\right)=1+\frac{c}{\ln n}+o\left(\frac{1}{\ln n}\right),
\]
so the Bertrand limit is \(L=c\). The comparison series with the same ratio is \(a_n\sim C/(n(\ln n)^c)\), because
\[
\frac{1}{(n+1)(\ln(n+1))^c}\Big/\frac{1}{n(\ln n)^c}
=1-\frac1n-\frac{c}{n\ln n}+o\left(\frac{1}{n\ln n}\right).
\]
For \(c>1\) that comparison series converges by Cauchy condensation, and for \(c<1\) it diverges. Hence \(L>1\) forces convergence and \(L<1\) forces divergence. The case \(L=1\) is genuinely undecided: \(1/(n\ln n)\) has \(L=1\) and diverges, while a series can be built with \(L=1\) that converges, so the test is silent there. Raabe's test is the same computation without the logarithm and is also silent when its limit is one.
