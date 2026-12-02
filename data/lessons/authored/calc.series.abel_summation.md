# Abel summation by parts

## The summation identity

Abel summation rewrites a sum of products using partial sums. With \(A_n = a_1 + \cdots + a_n\), the identity is \(\sum_{n=1}^{N} a_n b_n = A_N b_N + \sum_{n=1}^{N-1} A_n (b_n - b_{n+1})\). For \(a_n = 1\) and \(b_n = 1/n\) at \(N = 3\) both sides give \(1 + 0.5 + 0.3333 = 1.8333\).

## Applying it to a product

The identity converts a product into a sum weighted by the change in \(b\). For \(a_n = (-1)^{n-1}\) the partial sums stay in the pair 0 and 1, while \(b_n = 1/n\) decreases, so the tail is bounded by \(b_{N+1}\). At \(N = 4\) the tail \(1/5 - 1/6 + 1/7 - 1/8\) equals 0.0512, below the bound 0.2.

## Dirichlet's test

Dirichlet's test follows: bounded partial sums of \(a_n\) plus a decreasing \(b_n\) with limit zero give convergence. The series \(\sum \sin(n)/n\) qualifies, since the partial sums of \(\sin(n)\) never exceed \(1/\sin(1/2) \approx 2.086\). The first four terms total 1.1539. The bound keeps every later partial sum finite.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Let \(a_n=(-1)^{n-1}\) and \(b_n=1/n\), with \(N=4\). The left side is
\[
1-\frac12+\frac13-\frac14=0.583333.
\]
The partial sums of \(a_n\) alternate: \(A_1=1\), \(A_2=0\), \(A_3=1\), \(A_4=0\). The right side is
\[
A_4b_4+\sum_{n=1}^{3}A_n(b_n-b_{n+1})
=0+1\left(1-\frac12\right)+0+1\left(\frac13-\frac14\right)
=0.5+0.083333=0.583333,
\]
which matches. The identity has moved the cancellation from the product terms into the partial sums, where it is easier to bound.

## Derivation

Start from \(a_n=A_n-A_{n-1}\), with \(A_0=0\). Then
\[
\sum_{n=1}^{N}a_nb_n=\sum_{n=1}^{N}(A_n-A_{n-1})b_n
=\sum_{n=1}^{N}A_nb_n-\sum_{n=1}^{N}A_{n-1}b_n.
\]
Reindex the second sum by \(m=n-1\):
\[
\sum_{n=1}^{N}A_{n-1}b_n=\sum_{m=0}^{N-1}A_mb_{m+1}
=\sum_{n=1}^{N-1}A_nb_{n+1},
\]
since \(A_0=0\). Subtracting leaves
\[
\sum_{n=1}^{N}a_nb_n=A_Nb_N+\sum_{n=1}^{N-1}A_n(b_n-b_{n+1}).
\]
Dirichlet's test follows: if the partial sums \(A_n\) stay bounded by \(M\) and \(b_n\) decreases to zero, then
\[
\left|\sum_{n=N+1}^{M}a_nb_n\right|\le 2Mb_{N+1},
\]
so the tail tends to zero and \(\sum a_nb_n\) converges.
