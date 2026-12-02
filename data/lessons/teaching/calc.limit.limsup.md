# Limit Superior and Limit Inferior

**Limit superior:** the least number that the suprema of the tails of a sequence approach, with the limit inferior the matching infimum; the two agree exactly when the sequence converges.

## The eventual envelope

The limit superior of a bounded sequence is the infimum, over all starting points, of the supremum of the tail from that point onward. As the starting point moves to the right the tail loses terms and its supremum can only fall or stay level, so these suprema form a decreasing sequence bounded below, and its infimum is the limit superior. The limit inferior is the same construction with supremum and infimum swapped. Together they describe the eventual envelope of the sequence: the highest and lowest levels the terms keep returning near.

## Convergence and the two limits

A bounded sequence converges exactly when its limit superior and limit inferior are equal. When the two numbers are the same, the whole tail is squeezed between values that are equal in the limit, so the sequence has that common value as a limit. When the two differ, the sequence keeps visiting two separated levels and cannot converge, as the alternating sequence between minus one and one does, with limit superior one and limit inferior minus one. The pair therefore detects oscillation that a single limit cannot.

## Uses and comparison

Limit superior and limit inferior are the right tool when a limit may fail to exist but a decision is still needed. The ratio test and the root test for series are stated with limit superior precisely because the ratios need not converge. The oscillation of a function, and hence continuity, can be expressed through the same shrinking-envelope idea. And a sequence has a convergent subsequence exactly when its limit inferior is at most its limit superior and both are finite, which is the Bolzano-Weierstrass theorem in this language.

## Theorem (Limit superior)

For a real sequence \((x_{n})\), put \(s_{n} = \sup_{k \ge n} x_{k}\). The sequence \((s_{n})\) is nonincreasing in the extended reals, so it has a limit
\[
\limsup_{n \to \infty} x_{n} = \lim_{n \to \infty} s_{n} = \inf_{n} \sup_{k \ge n} x_{k} .
\]
The limit inferior is defined with infima in place of suprema. The sequence converges in the extended sense exactly when \(\liminf x_{n} = \limsup x_{n}\), and then the common value is the limit.

## Proof

Each \(s_{n}\) is a supremum over a smaller set than \(s_{n-1}\), so \(s_{n} \le s_{n-1}\): the sequence is nonincreasing. A nonincreasing sequence in the extended reals always has a limit, namely its infimum. For the convergence criterion, if \(L = \liminf x_{n} = \limsup x_{n}\), then for every \(\varepsilon > 0\) eventually \(x_{n} > L - \varepsilon\) and eventually \(x_{n} < L + \varepsilon\), so \(|x_{n} - L| < \varepsilon\) eventually. Conversely, if \(x_{n} \to L\), every tail supremum and infimum lies within \(\varepsilon\) of \(L\), so both extended limits equal \(L\).

## Worked example

For \(x_{n} = (-1)^{n}\left(1 + \frac{1}{n}\right)\), the even terms are \(1 + 1/n\) and the odd terms are \(-(1 + 1/n)\). Every tail contains values arbitrarily close to \(1\) from below and values close to \(-1\) from above, so
\[
\limsup_{n \to \infty} x_{n} = 1, \qquad \liminf_{n \to \infty} x_{n} = -1 .
\]
The two differ, so the sequence does not converge.

**Answer.** \(\limsup x_{n} = 1\) and \(\liminf x_{n} = -1\); the sequence diverges by oscillation.

**Check.** The even subsequence \(x_{2m} = 1 + 1/(2m)\) decreases to \(1\) and the odd subsequence \(x_{2m+1} = -1 - 1/(2m+1)\) increases to \(-1\), which confirms both extended limits.

### Common mistake

\(\limsup\) is not the supremum of the set of values. For \(x_{n} = 1/n\) the supremum is \(1\), attained at \(n = 1\), while \(\limsup x_{n} = 0\). The limit superior describes the eventual behaviour of every tail, not the largest value ever taken.
