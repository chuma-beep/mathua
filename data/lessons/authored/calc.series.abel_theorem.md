# Abel's theorem for power series

Abel's theorem extends a power series to the boundary of its interval when the boundary series converges. The boundary value is the limit of the interior sums.

## Power series at the boundary

A power series converges inside its radius and may converge at an endpoint. Abel's theorem relates the endpoint sum to the limit of the function from inside. The theorem requires convergence at the endpoint.

## Abel's theorem

If the series converges at the endpoint, the sum equals the limit of the function as x approaches the endpoint from inside. The limit is one-sided. The theorem does not claim convergence when the endpoint series diverges.

## An interior check

At a point strictly inside the radius, the geometric series can be summed directly. For a ratio of one half, the sum is two. This checks the formula before taking a boundary limit.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Worked example

The series \(\sum_{n\ge 1}(-1)^{n-1}/n\) converges to \(\ln 2\), so Abel's theorem predicts
\[
\lim_{x\to 1^-}\sum_{n\ge 1}\frac{(-1)^{n-1}}{n}x^n=\ln 2.
\]
Inside the radius the sum is \(\ln(1+x)\), and \(\ln(1+1)=\ln 2\). At \(x=0.9\) the series gives \(\ln 1.9=0.641854\), and the tenth partial sum is \(0.641854\) to six places, while at \(x=0.99\) the sum is \(0.688134=\ln 1.99\). The interior sums approach the boundary value from below.

## Derivation

Let \(A_n=a_1+\cdots+a_n\) and suppose \(|A_n|\le M\) and \(\sum a_n=A\). For \(0\le x\le 1\), Abel summation gives
\[
\sum_{n>N}a_nx^n=-A_Nx^{N+1}+(1-x)\sum_{n>N}A_nx^n,
\]
so
\[
\left|\sum_{n>N}a_nx^n\right|\le Mx^{N+1}+M(1-x)\frac{x^{N+1}}{1-x}=2Mx^{N+1}.
\]
The same bound holds at \(x=1\) with \(2M\) replaced by the size of the convergent tail, which tends to zero as \(N\to\infty\). Fix \(\varepsilon>0\) and choose \(N\) so that the tail at \(x=1\) and the bound \(2Mx^{N+1}\) for \(x\le 1-\delta\) are both below \(\varepsilon\). On the compact interval \([0,1-\delta]\) the partial sums converge uniformly, so the sum is continuous there. Letting \(\delta\to 0\) after \(N\) is fixed gives
\[
\lim_{x\to 1^-}\sum a_nx^n=\sum a_n.
\]
Convergence at the endpoint is the hypothesis that cannot be dropped: \(\sum x^n\) has no limit as \(x\to 1^-\) although the function \(1/(1-x)\) is defined inside the interval.
