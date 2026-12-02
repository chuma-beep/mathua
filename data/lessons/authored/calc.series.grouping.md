# Grouping the terms of a series

## Parentheses in a series

Parentheses merge neighbouring terms, so a grouped series is the sequence of partial sums at selected indices. The series \(1 - 1 + 1 - 1 + \cdots\) has partial sums 1, 0, 1, 0. Grouped as \((1-1) + (1-1) + \cdots\) every partial sum is 0. The grouped series converges to 0.

## Grouping a convergent series

Grouping a convergent series never changes its sum, because the grouped partial sums are a subsequence of the original ones. The alternating harmonic series equals \(\ln 2\). Grouped in pairs it reads \(1/2 + 1/12 + 1/30 + \cdots\). The first three groups total 0.6167 against 0.6931.

## Grouping a divergent series

Grouping a divergent series can manufacture a limit. The terms of \(1 - 1 + 1 - 1 + \cdots\) never tend to zero, so the series diverges, yet one grouping makes it look like 0 and another like 1. The lesson is one-directional: parentheses are safe after convergence is known, not before.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Group the alternating harmonic series in pairs:
\[
\left(1-\frac12\right)+\left(\frac13-\frac14\right)+\left(\frac15-\frac16\right)+\cdots
=\frac12+\frac1{12}+\frac1{30}+\cdots
\]
The grouped partial sums are \(0.5\), \(0.583333\), \(0.616667\), \(0.634524\), and they approach \(\ln 2=0.693147\). This is legitimate because the original series converges: the grouped partial sums are the original partial sums at the even indices, a subsequence of a convergent sequence, so they have the same limit. Grouping did not create the value, it only displayed the positive terms of the same sum.

For contrast, \(1-1+1-1+\cdots\) diverges, yet grouping as \((1-1)+(1-1)+\cdots\) gives partial sums \(0,0,0,\dots\), which converge to \(0\). Grouping after convergence is safe; grouping before it is not.

## Derivation

Let \(\sum a_n\) converge to \(L\) and let \(n_1<n_2<\cdots\) be the indices at which groups end. The grouped series is \(\sum b_k\) with \(b_k=a_{n_{k-1}+1}+\cdots+a_{n_k}\), and its partial sums are
\[
B_K=b_1+\cdots+b_K=a_1+\cdots+a_{n_K}=S_{n_K},
\]
a subsequence of the original partial sums \(S_N\). Since \(S_N\to L\), every subsequence converges to \(L\), so the grouped series converges to \(L\). This argument uses convergence of the original series and nothing else.

The converse fails. A grouped series can converge while the original oscillates between group boundaries, as the \(1-1+1-\cdots\) example shows. The obstruction is that the omitted partial sums inside each group need not settle. If the terms tend to zero and the group lengths are bounded, then the partial sums inside a group differ from the group endpoint by at most the sum of the group, which tends to zero, and convergence does pass back. Without such a condition, parentheses may only be added after convergence is known.
