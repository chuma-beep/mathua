# Uniform convergence on a set

Uniform convergence controls a whole family of functions at once. Pointwise convergence fixes one \(x\) at a time, while uniform convergence asks for one bound that works for every \(x\) in the set.

## Sequences of functions

A sequence \(f_n\) converges uniformly to \(f\) on a set \(S\) when
\[
\sup_{x\in S}|f_n(x)-f(x)|\to0.
\]
The supremum is taken before the limit. If the supremum stays away from zero, the convergence is only pointwise.

For \(f_n(x)=x^n\) on \([0,1]\), the pointwise limit is zero for \(x<1\) and 1 at \(x=1\). The supremum of \(|f_n|\) is 1 for every \(n\), so the convergence is not uniform. On \([0,1/2]\) the supremum is \((1/2)^n\), which tends to zero.

## Series of functions

A series of functions converges uniformly when its sequence of partial sums does. The Weierstrass M-test gives a direct sufficient condition. If \(|f_n(x)|\le M_n\) for every \(x\) and \(\sum M_n\) converges, then \(\sum f_n\) converges uniformly.

The test turns a function question into a numerical one. A bound such as \(1/n^2\) is summable, so the series is uniform. A bound such as \(1/n\) is not summable, and the test gives no conclusion.

## The supremum test

The definition and the M-test are two views of the same idea. The definition asks for the actual supremum of the remainder. The M-test replaces that supremum by a simpler numerical bound.

When a series converges on a closed interval by the alternating-series test, the remainder is bounded by the first omitted term. If that bound is independent of \(x\) and tends to zero, the convergence is uniform. On a half-open interval the same bound may fail at the endpoint, which is why the endpoint often decides the answer.

## Worked example

Let \(f_n(x)=x^n\) on \([0,1)\). For each fixed \(x<1\), \(x^n\to0\), so the pointwise limit is zero. But
\[
\sup_{0\le x<1}|f_n(x)-0|=1
\]
for every \(n\), because \(x^n\) can be made as close to one as desired by taking \(x\) close to one. The convergence is not uniform. Restrict to \([0,1/2]\) and the supremum is \((1/2)^n\to0\), so the convergence is uniform there. The difference matters for continuity: on \([0,1]\), where \(f_n(1)=1\) for every \(n\), every \(f_n\) is continuous, and the pointwise limit is zero below one and one at one, which is discontinuous. Uniform convergence would have preserved continuity. Uniform convergence would have preserved continuity.

## Derivation

Uniform convergence on \(S\) means
\[
\sup_{x\in S}|f_n(x)-f(x)|\to0.
\]
Equivalently, for every \(\varepsilon>0\) there is \(N\) such that \(|f_n(x)-f(x)|<\varepsilon\) for all \(n>N\) and all \(x\in S\); the same \(N\) works for every point. This is stronger than pointwise convergence, where \(N\) may depend on \(x\).

If each \(f_n\) is continuous and \(f_n\to f\) uniformly on \(S\), then \(f\) is continuous. Fix \(x_0\in S\) and \(\varepsilon>0\). Choose \(N\) with \(\sup|f_N-f|<\varepsilon/3\). Continuity of \(f_N\) gives \(\delta>0\) such that \(|f_N(x)-f_N(x_0)|<\varepsilon/3\) when \(|x-x_0|<\delta\). Then
\[
|f(x)-f(x_0)|\le|f(x)-f_N(x)|+|f_N(x)-f_N(x_0)|+|f_N(x_0)-f(x_0)|<\varepsilon.
\]
The Weierstrass M-test gives a practical sufficient condition: if \(|f_n(x)|\le M_n\) for all \(x\in S\) and \(\sum M_n\) converges, then \(\sum f_n\) converges uniformly on \(S\), because the tail is bounded by the tail of a convergent numerical series.
