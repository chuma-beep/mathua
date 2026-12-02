# Kummer's test

Kummer's test compares a series against a chosen positive sequence. It contains the ratio test and Raabe's test as special cases and makes the comparison explicit.

## Kummer's comparison

Choose a positive sequence \(b_n\) whose reciprocal series diverges. For a series of positive terms \(a_n\) define
\[
L=\lim_{n\to\infty}\left(b_n\frac{a_n}{a_{n+1}}-b_{n+1}\right).
\]
If \(L>0\) the series converges. If \(L<0\) it diverges. The comparison sequence is a tool, not part of the answer, so a well-chosen \(b_n\) turns a hard limit into a short expansion.

The term \(b_n a_n/a_{n+1}\) is designed to cancel the leading growth of \(b_{n+1}\). What remains is the first correction, and its sign decides the test.

## Linear comparison sequences

Take \(b_n=cn\) and \(a_n=1/n^p\). Then
\[
b_n\frac{a_n}{a_{n+1}}=cn\left(1+\frac1n\right)^p=cn+cp+O\left(\frac1n\right).
\]
Subtracting \(b_{n+1}=c(n+1)\) leaves \(c(p-1)\). Thus \(L=c(p-1)\), which is positive exactly when \(p>1\).

A logarithmic factor in \(b_n\) can be used as well. With \(b_n=cn\ln n\) and \(a_n=1/(n(\ln n)^p)\), the same cancellation leaves \(c(p-1)\).

## Rational-term comparison

A term with an extra factor \(n+1\) in the denominator behaves like \(1/n^{p+1}\). With \(b_n=cn\),
\[
b_n\frac{a_n}{a_{n+1}}=c\left(1+\frac1n\right)^{p-1}(n+2).
\]
Subtracting \(c(n+1)\) leaves \(cp\), so the limit is \(cp\). The shift raises the effective exponent by one, and Kummer's test reports that increase directly.

## Worked example

Test \(\sum 1/n^2\) with \(b_n=n\). Then
\[
b_n\frac{a_n}{a_{n+1}}-b_{n+1}
=n\cdot\frac{(n+1)^2}{n^2}-(n+1)
=\frac{(n+1)^2-n(n+1)}{n}
=\frac{n+1}{n}=1+\frac1n,
\]
so \(L=1>0\) and the series converges. With the choice \(b_n=1\), whose reciprocal series diverges,
\[
\frac{a_n}{a_{n+1}}-1=\frac{(n+1)^2}{n^2}-1=\frac{2}{n}+\frac1{n^2}\to 0,
\]
so \(L=0\) and the test is silent. The comparison sequence is a tool: a good choice exposes the first correction, a poor one hides it.

## Derivation

Let \(b_n>0\) with \(\sum 1/b_n\) divergent and define
\[
L=\lim_{n\to\infty}\left(b_n\frac{a_n}{a_{n+1}}-b_{n+1}\right).
\]
If \(L>0\), choose \(c\) with \(0<c<L\). For large \(n\),
\[
b_na_n-b_{n+1}a_{n+1}\ge ca_{n+1}.
\]
Summing from \(n=1\) to \(N\) telescopes the left side:
\[
b_1a_1-b_{N+1}a_{N+1}\ge c\sum_{n=1}^{N}a_{n+1}.
\]
The partial sums of \(\sum a_{n+1}\) are bounded by \(b_1a_1/c\), so the series converges. If \(L<0\), the same inequality with the sign reversed gives \(b_{n+1}a_{n+1}\ge b_na_n\) for large \(n\), so \(b_na_n\) is eventually nondecreasing and bounded below by a positive number \(d\). Then \(a_n\ge d/b_n\), and \(\sum a_n\) diverges by comparison with \(\sum 1/b_n\). The ratio test is the choice \(b_n=1\), and Raabe's test is the choice \(b_n=n\), which is why Kummer contains both.
