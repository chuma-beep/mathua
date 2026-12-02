# Cauchy condensation test

The Cauchy condensation test replaces a series of positive terms by a sparse series. The sparse series is often geometric, so a convergence question becomes an algebra question about one ratio.

## Condensing the series

Let \(a_n\) be nonnegative and nonincreasing. The original series and the condensed series share the same convergence behaviour:
\[
\sum_{n=1}^{\infty} a_n \quad \text{and} \quad \sum_{n=0}^{\infty} 2^n a_{2^n}.
\]
The condensed term is \(b_n=2^n a_{2^n}\). Each block of terms between \(2^n\) and \(2^{n+1}-1\) is bounded above and below by a multiple of \(b_n\), which is why the two series cannot disagree.

If a problem gives \(a_n\), the first step is to substitute \(2^n\) for \(n\) and simplify. The exponent of the condensed term is usually the whole question.

## The condensed geometric series

For the p-series \(a_n=1/n^p\) the condensed term is
\[
b_n=2^n\cdot\frac{1}{(2^n)^p}=2^{n(1-p)}.
\]
This is geometric with ratio \(2^{1-p}\). When \(p>1\) the ratio is below 1 and the original series converges. When \(p\le1\) the ratio is at least 1 and the series diverges.

The denominator of the ratio is a power of two. Writing the ratio as \(1/m\) makes \(m=2^{p-1}\), which is an integer for every integer \(p\ge2\).

## Summing the condensed series

When the condensed series is geometric, its sum follows from the first term and the ratio. The first term is \(b_0=a_1\). For \(a_n=1/n^p\) this term is 1 and the sum is
\[
S=\frac{1}{1-2^{1-p}}=\frac{2^{p-1}}{2^{p-1}-1}.
\]
A larger exponent makes the denominator closer to the numerator, so the sum approaches 1 from above. The condensed sum is not the sum of the original series. It is a comparison series, and only its convergence or divergence is shared.

## Worked example

For \(a_n=1/n^2\) the condensed series is
\[
\sum_{k\ge 0}2^k\frac{1}{(2^k)^2}=\sum_{k\ge 0}2^{-k}=2.
\]
The original series sums to \(\pi^2/6=1.644934\). The condensed sum is not equal to it; the test only compares convergence. The block estimate shows why both converge: on the block \(2^k\le n<2^{k+1}\) there are \(2^k\) terms, each between \(1/2^{2k+2}\) and \(1/2^{2k}\), so the block lies between \(2^{-k-2}\) and \(2^{-k}\). Summing the upper bounds gives \(2\) and the lower bounds give \(1/2\), and both are finite geometric series.

## Derivation

Let \(a_n\ge 0\) and \(a_{n+1}\le a_n\). For \(n\) in the block \(2^k\le n\le 2^{k+1}-1\), monotonicity gives
\[
a_{2^{k+1}}\le a_n\le a_{2^k}.
\]
The block has \(2^k\) terms, so
\[
2^ka_{2^{k+1}}\le \sum_{n=2^k}^{2^{k+1}-1}a_n\le 2^ka_{2^k}.
\]
Summing over \(k\) from \(0\) to \(K\) and dropping the first term,
\[
\frac12\sum_{k=1}^{K+1}2^ka_{2^k}\le \sum_{n=1}^{2^{K+1}-1}a_n\le \sum_{k=0}^{K}2^ka_{2^k}.
\]
The middle sum is the partial sum of \(\sum a_n\) over a range that ends at \(2^{K+1}-1\); the partial sums increase because the terms are nonnegative. The right inequality shows that a convergent condensed series bounds every partial sum, so \(\sum a_n\) converges. The left inequality, written with \(k\) shifted, shows that a divergent condensed series forces the partial sums of \(\sum a_n\) to grow without bound. Hence the two series converge or diverge together, and the test says nothing about their sums.
