# Operations on Series

**Operations on series:** term-by-term addition, scalar multiplication and grouping preserve convergence, so convergent series can be combined like finite sums under simple rules.

## Adding and scaling

Two convergent series can be added term by term, and the sum of the result is the sum of the two sums, because the partial sums add and the limit of a sum is the sum of the limits. Multiplying every term of a convergent series by a constant scales every partial sum, so the series stays convergent and its sum is scaled by the same constant. These two operations make the convergent series over a fixed index set into a kind of vector space, closed under finite linear combinations with the expected sums.

## Grouping

Inserting parentheses into a convergent series does not change its sum, because the grouped partial sums are a subsequence of the original partial sums and a subsequence of a convergent sequence has the same limit. Removing parentheses is not always allowed, and rearranging the terms is a different operation: the alternating harmonic series converges, but rearranged it can be made to converge to a different number or to diverge. The asymmetry is the reason grouping is permitted only from a convergent series to its grouped form, and not the other way.

## Products and rearrangement

Rearranging the terms of an absolutely convergent series never changes its sum, but a conditionally convergent series can be rearranged to produce any sum, which is the substance of the Riemann rearrangement theorem. Multiplying two series needs the Cauchy product, whose convergence is guaranteed when at least one factor is absolutely convergent. These cautions matter because the ordinary algebra of finite sums does not transfer without the extra hypothesis of absolute convergence.

## Worked example

Let \(\sum a_n=\sum 1/2^n=1\) and \(\sum b_n=\sum 1/3^n=1/2\). Then
\[
\sum(a_n+b_n)=\sum\left(\frac1{2^n}+\frac1{3^n}\right)=1+\frac12=\frac32,
\]
and \(\sum 3a_n=3\). The partial sums add and the limits add, so no new convergence argument is needed. Grouping is also safe here: pairing the terms of a convergent series gives a subsequence of its partial sums, hence the same sum. Rearranging is a different operation and is not safe in general. The alternating harmonic series sums to \(\ln2\), while the rearrangement that takes two positive terms for every negative one sums to \(\frac32\ln2\). A convergent series with a finite number of negative terms can be rearranged freely; a conditionally convergent one cannot.

## Derivation

Let \(A_N=\sum_{n\le N}a_n\to A\) and \(B_N=\sum_{n\le N}b_n\to B\). For the sum series, the partial sums are \(A_N+B_N\), which tend to \(A+B\) by the limit law for sums. For a scalar \(c\), the partial sums are \(cA_N\to cA\). These two facts make the convergent series a vector space under termwise operations, and finite linear combinations behave as expected.

Grouping is justified because the partial sums of the grouped series are \(A_{n_k}\) for an increasing sequence of indices \(n_k\), a subsequence of a convergent sequence, so they converge to the same limit. Ungrouping is not reversible without a hypothesis, since the partial sums inside a group need not settle.

Rearrangement is governed by absolute convergence. If \(\sum|a_n|<\infty\), the positive and negative parts each converge, and every rearrangement has the same sum. If \(\sum a_n\) converges but \(\sum|a_n|\) diverges, the positive and negative parts both diverge, and for any target \(L\) a rearrangement can be built with partial sums approaching \(L\); this is the Riemann rearrangement theorem. The distinction is the reason the operations in this lesson are stated for convergent series with the order fixed.
