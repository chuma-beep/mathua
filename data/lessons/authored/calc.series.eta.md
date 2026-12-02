# The Dirichlet eta function

## Alternating the zeta series

The eta function alternates the zeta terms: \(\eta(s) = \sum_{n=1}^{\infty} (-1)^{n-1} n^{-s}\). At \(s = 1\) the series is \(1 - 1/2 + 1/3 - 1/4 + \cdots\), whose first four terms total 0.5833 and whose limit is \(\ln 2 \approx 0.6931\). Alternation makes the series converge at \(s = 1\), where zeta fails.

## Relation to the zeta function

Splitting the terms into even and odd parts gives \(\eta(s) = (1 - 2^{1-s})\zeta(s)\). At \(s = 2\) the factor is \(1 - 1/2 = 0.5\), so \(\eta(2) = 0.5 \times 1.6449 = 0.8225\). The direct partial sum after four terms is 0.7986, closing on the same value.

## Values at even integers

Combining the two formulas gives exact values at even integers. \(\eta(2) = \pi^2/12 \approx 0.8225\) and \(\eta(4) = 7\pi^4/720 \approx 0.9470\). The factor \(1 - 2^{1-s}\) grows with \(s\), so eta approaches zeta: at \(s = 10\) the factor is \(1 - 2^{-9} \approx 0.998\).

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

At \(s=2\),
\[
\eta(2)=1-\frac14+\frac19-\frac1{16}+\frac1{25}-\cdots
\]
The partial sums are \(1\), \(0.75\), \(0.861111\), \(0.798611\), \(0.838611\), \(0.810833\), and they close on \(0.822467\). The factor \(1-2^{1-s}\) at \(s=2\) is \(1/2\), so the closed form gives
\[
\eta(2)=\frac12\zeta(2)=\frac12\cdot\frac{\pi^2}{6}=\frac{\pi^2}{12}=0.822467.
\]
The alternating series converges at \(s=2\) much faster than the zeta series, because the error after \(N\) terms is below \(1/(N+1)^2\).

## Derivation

For \(\operatorname{Re}s>1\), split the zeta series into odd and even indices:
\[
\zeta(s)=\sum_{n\ge 1}\frac1{n^s}=\sum_{n\ \mathrm{odd}}\frac1{n^s}+\sum_{n\ \mathrm{even}}\frac1{n^s}.
\]
The even part is
\[
\sum_{k\ge 1}\frac1{(2k)^s}=2^{-s}\zeta(s),
\]
so the odd part is \((1-2^{-s})\zeta(s)\). The eta series is the odd part minus the even part:
\[
\eta(s)=\sum_{\mathrm{odd}}\frac1{n^s}-\sum_{\mathrm{even}}\frac1{n^s}=(1-2^{-s})\zeta(s)-2^{-s}\zeta(s)=(1-2^{1-s})\zeta(s).
\]
This proves the identity where both series converge absolutely. The eta series converges for \(\operatorname{Re}s>0\) by the alternating test, and the right side extends meromorphically, so the identity continues to the larger half-plane. At \(s=1\) the factor vanishes like \((1-s)\ln 2\) while \(\zeta\) has a simple pole, and the product tends to \(\ln 2\). At even integers the known zeta values give \(\eta(2)=\pi^2/12\) and \(\eta(4)=7\pi^4/720\).
