# Cesaro summability

Cesaro summability assigns a limit to some series that do not converge in the ordinary sense. It averages the partial sums instead of taking their limit directly.

## The Cesaro mean

The nth Cesaro mean is the average of the first n partial sums. A series is Cesaro summable when these averages converge. Ordinary convergence implies Cesaro convergence with the same sum.

## Convergence tests

A series that converges ordinarily is Cesaro summable. A series that oscillates symmetrically can be Cesaro summable even when its partial sums have no limit. The converse fails in general.

## The Cesaro sum

The Cesaro sum is the limit of the averages of the partial sums. For a convergent series it equals the ordinary sum. For a symmetric oscillating series it can be a finite value such as zero.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

A complete answer states the governing relation, substitutes the given values and reports the result with the correct sign and units.

## Worked example

The series \(1-1+1-1+\cdots\) has partial sums \(s_n=1,0,1,0,\ldots\), which have no limit. The Cesaro means are
\[
\sigma_n=\frac{s_1+\cdots+s_n}{n}=1,\ \frac12,\ \frac23,\ \frac12,\ \frac35,\ \frac12,\ldots
\]
and \(\sigma_n\to 1/2\), because the odd \(n\) give \((n+1)/(2n)\to 1/2\) and the even \(n\) give exactly \(1/2\). The series is Cesaro summable to \(1/2\) although it is not convergent. For contrast, \(\sum 2^{-n}\) has \(s_n=1-2^{-n}\to 1\), and its Cesaro means also tend to \(1\).

## Derivation

Suppose \(s_n\to s\). For any fixed \(N\le n\),
\[
|\sigma_n-s|\le\frac{1}{n}\sum_{k=1}^{N}|s_k-s|+\frac{1}{n}\sum_{k=N+1}^{n}|s_k-s|.
\]
Given \(\varepsilon>0\), choose \(N\) so that \(|s_k-s|<\varepsilon/2\) for \(k>N\). The first sum is a fixed number \(C_N\), so for \(n\) large enough \(C_N/n<\varepsilon/2\). Then \(|\sigma_n-s|<\varepsilon\), which proves \(\sigma_n\to s\). Applying this to the partial sums of a series shows that ordinary convergence implies Cesaro convergence with the same sum. The implication is strict: the alternating series above is Cesaro summable but not convergent. Cesaro summability is therefore a generalised notion of sum, and it is linear: if \(\sum a_n\) and \(\sum b_n\) are Cesaro summable to \(A\) and \(B\), then \(\sum(\alpha a_n+\beta b_n)\) is Cesaro summable to \(\alpha A+\beta B\), because the means are linear in the partial sums.
