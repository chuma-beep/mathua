# Estimating the sum of a series

## The alternating remainder



For an alternating series the remainder is bounded by the next term.

The bound is tight enough for numerical estimates.

Stop when the next term falls below the requested accuracy.

The next term is a convenient error bound because the alternating signs force the true sum to lie between consecutive partial sums. The estimate is therefore both simple and reliable.

## The integral remainder



The integral test gives upper and lower bounds for a sum.

The remainder lies between two adjacent integrals.

The bounds improve as the terms decrease faster.

The integral test converts a discrete tail into an area that can be computed. The upper and lower bounds differ by the first omitted term, so the interval shrinks as N grows.

## Choosing enough terms



Decide the accuracy first.

Use the remainder bound to solve for the number of terms.

Report the estimate with its error bound.

Accuracy requirements determine how many terms are needed, not the other way round. Report the bound alongside the estimate so the reader knows how much to trust the digits.

## Worked example

Estimate \(\sum_{n\ge 0}(-1)^n/n!=1/e\) to within \(10^{-4}\). The terms \(1/n!\) decrease to zero, so the alternating remainder bound says that stopping after the term \(1/N!\) leaves an error of at most \(1/(N+1)!\). The first factorial above \(10^4\) is \(8!=40320\), so truncating after \(n=7\) suffices:
\[
1-1+\frac12-\frac16+\frac1{24}-\frac1{120}+\frac1{720}-\frac1{5040}=0.3678571.
\]
The true value is \(1/e=0.3678794\), and the error is \(2.23\times 10^{-5}\), below the bound \(1/8!=2.48\times 10^{-5}\). The partial sums bracket the limit: the sum through \(n=6\) is \(0.3680556\), above \(1/e\), and the sum through \(n=7\) is below it.

## Derivation

Let \(s_N=\sum_{n=0}^{N}(-1)^na_n\) with \(a_n\) decreasing to zero. The remainder is
\[
R_N=\sum_{n=N+1}^{\infty}(-1)^na_n.
\]
Group consecutive pairs:
\[
R_N=(-1)^{N+1}\left[(a_{N+1}-a_{N+2})+(a_{N+3}-a_{N+4})+\cdots\right].
\]
Each bracket is nonnegative because \(a_n\) decreases, so the bracket lies between its first term \(a_{N+1}\) and the full alternating tail, which is at most \(a_{N+1}\). Hence \(|R_N|\le a_{N+1}\), and its sign is \((-1)^{N+1}\). The bound is the first omitted term, and the true sum lies between consecutive partial sums. For a series with a positive remainder after the alternating part, add the size of that remainder to the error bound.
