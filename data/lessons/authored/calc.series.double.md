# Convergence of double series

## Sums over a grid

A double series sums \(a_{mn}\) over the grid of positive integers. Taking \(a_{mn} = 2^{-m-n}\), the two-by-two block totals \(0.75 \times 0.75 = 0.5625\) while the full grid totals 1. Each larger square block adds the missing outer row and column, so the block totals increase toward the limit.

## Absolute convergence

Absolute convergence means \(\sum |a_{mn}|\) is finite. Then every exhaustion of the grid gives the same total. With \(a_{mn} = (-1)^{m+n}2^{-m-n}\) the absolute sum is 1. The signed sum separates into the square of \(\sum (-1)^m 2^{-m} = -1/3\), giving \(1/9\). The order of summation cannot change it.

## Separating the factors

When \(a_{mn} = b_m c_n\) and both factor series converge absolutely, the double sum is the product of the sums. With \(b_m = 3^{-m}\) and \(c_n = 2^{-n}\) the factors total \(1/2\) and 1, so the grid totals 0.5. The two-by-two block gives \(0.4444 \times 0.75 = 0.3333\), on the way to that value.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Take \(a_{mn}=1\) when \(m=n\), \(a_{mn}=-1\) when \(m=n+1\), and \(a_{mn}=0\) otherwise. Summing each row first gives
\[
\sum_{m\ge 1}\sum_{n\ge 1}a_{mn}=1+0+0+\cdots=1,
\]
because row one holds \(a_{11}=1\) and no negative entry, while every later row holds \(a_{m,m}=1\) and \(a_{m,m-1}=-1\). Summing each column first gives
\[
\sum_{n\ge 1}\sum_{m\ge 1}a_{mn}=0+0+0+\cdots=0,
\]
because column \(n\) holds \(a_{nn}=1\) and \(a_{n+1,n}=-1\). The two iterated sums disagree, so the double sum cannot be assigned a value by exhaustion. The absolute sum is infinite, since every diagonal and every subdiagonal entry contributes one, which is exactly the hypothesis that Fubini needs.

## Derivation

For a nonnegative grid, Tonelli's theorem for counting measure says that the square partial sums
\[
S_{MN}=\sum_{m\le M}\sum_{n\le N}a_{mn}
\]
increase with \(M\) and \(N\), and that all iterated sums equal the common limit in \([0,\infty]\). If \(\sum_{m,n}|a_{mn}|<\infty\), split \(a_{mn}=a_{mn}^+-a_{mn}^-\) into positive and negative parts. Tonelli applies to each part separately, both have finite total, and subtraction gives
\[
\sum_{m}\sum_{n}a_{mn}=\sum_{n}\sum_{m}a_{mn}=\sum_{m,n}a_{mn},
\]
with every exhaustion of the grid giving the same value. Absolute convergence is therefore the condition that makes the order of summation irrelevant. The example shows that without it the two iterated sums can differ by any amount. The product rule is a special case: if \(a_{mn}=b_mc_n\) and \(\sum|b_m|\) and \(\sum|c_n|\) are finite, Tonelli factors the double sum into \((\sum b_m)(\sum c_n)\).
