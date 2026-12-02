# Subsequences and the Bolzano-Weierstrass theorem

## What a subsequence is

A subsequence keeps the terms of a sequence in order while deleting some of them, so its indices satisfy \(n_1 < n_2 < \cdots\). For \(a_n = (-1)^n\) the even indices give \(1, 1, 1, \ldots\) and the odd indices give \(-1, -1, -1, \ldots\). Both subsequences are constant, yet the original sequence has no limit.

## Bolzano-Weierstrass

Bolzano-Weierstrass says every bounded sequence of real numbers has a convergent subsequence. The sequence \(a_n = (-1)^n (1 + 1/n)\) stays inside the interval from -2 to 2. Its even terms are \(1 + 1/n\), which equal 1.5, 1.25 and 1.125 at \(n = 2, 4, 8\) and tend to 1. Boundedness alone supplies the convergent thread.

## Subsequential limits

A subsequential limit is the limit of some convergent subsequence. For \(a_n = (-1)^n + 1/n\) the even terms tend to 1 and the odd terms tend to -1, so the set of subsequential limits is the pair \(\{1, -1\}\). The largest is the limit superior and the smallest is the limit inferior. Both are attained here.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Let \(a_n=(-1)^n(1+1/n)\). The even terms are \(a_{2k}=1+1/(2k)\), which decrease to \(1\). The odd terms are \(a_{2k+1}=-(1+1/(2k+1))\), which increase to \(-1\). The original sequence has no limit, because the two subsequences disagree. Both subsequences are convergent, so the subsequential limits \(1\) and \(-1\) exist, and they are the largest and smallest possible limits of subsequences. Bolzano-Weierstrass applies because the sequence is bounded between \(-2\) and \(2\), and it promises at least one convergent subsequence without naming it.

## Derivation

A subsequence is \(a_{n_k}\) with \(n_1<n_2<\cdots\). Since \(n_k\ge k\), the indices run to infinity. If \(a_n\to L\) and \(\varepsilon>0\), the \(N\) from the definition works for the subsequence as well, because \(n_k>N\) once \(k>N\). Hence every subsequence of a convergent sequence converges to the same limit.

The converse fails, as the example shows. Bolzano-Weierstrass says every bounded sequence of real numbers has a convergent subsequence. One proof: call an index \(n\) a peak if \(a_n\ge a_m\) for every \(m>n\). If there are infinitely many peaks, their values form a nonincreasing sequence bounded below, which converges. If there are only finitely many, choose an index beyond the last peak; then some later term exceeds it, and repeating produces a strictly increasing subsequence, which converges because it is bounded above. Either way a convergent subsequence exists. The set of subsequential limits is closed, and its largest and smallest elements are the limit superior and limit inferior. A sequence converges exactly when those two coincide.
