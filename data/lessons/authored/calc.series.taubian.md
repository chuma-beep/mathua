# Tauberian theorems

A Tauberian theorem recovers ordinary convergence from a generalized sum under an extra condition. The condition rules out oscillation.

## Tauberian implication

A generalized method may sum a divergent series. A Tauberian theorem adds a hypothesis that forces ordinary convergence. The conclusion is then the same sum.

## The condition

A common condition bounds the terms or their partial sums. Without such a condition, a generalized sum does not imply convergence. The condition is the price of the implication.

## A counterexample

The series with terms alternating between plus one and minus one has a Cesaro mean but does not converge. The terms do not tend to zero. This shows why the Tauberian hypothesis is necessary.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Worked example

The series \(1-1+1-\cdots\) is Cesaro summable to \(1/2\) but not convergent, so Cesaro summability alone does not imply convergence. The Tauberian condition \(na_n\to0\) fails here, since \(n(-1)^n\) grows. For a series that does satisfy the condition, take \(a_n=1/n^2\). The ordinary partial sums converge, so they are also Cesaro summable, and \(na_n=1/n\to0\). The theorem runs in the useful direction: if a generalized method sums \(\sum a_n\) and the terms are small enough that \(na_n\to0\), then the ordinary partial sums converge to the same value.

## Derivation

Let \(S_n=\sum_{k\le n}a_k\) and let \(\sigma_n=(S_1+\cdots+S_n)/n\) be the Cesaro means, with \(\sigma_n\to s\). Then
\[
S_n-\sigma_n=\frac1n\sum_{k=1}^{n}(S_n-S_k)
=\frac1n\sum_{k=1}^{n}\sum_{j=k+1}^{n}a_j
=\frac1n\sum_{j=1}^{n}(j-1)a_j.
\]
Therefore
\[
|S_n-\sigma_n|\le\frac1n\sum_{j=1}^{n}j|a_j|.
\]
If \(ja_j\to0\), the average of the null sequence \(j|a_j|\) also tends to zero, so \(S_n-\sigma_n\to0\). Since \(\sigma_n\to s\), it follows that \(S_n\to s\). This is Littlewood's Tauberian theorem with the condition \(na_n\to0\); the weaker condition \(a_n=O(1/n)\) also suffices with more work. The condition is exactly what rules out the oscillation in \(1-1+1-\cdots\), whose terms are too large for the average to pin down the partial sums. Tauberian theorems therefore convert a generalized sum into an ordinary one only when an extra size condition forbids the partial sums from oscillating.
