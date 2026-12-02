# Abel's test

Abel's test multiplies a convergent series by a bounded monotone factor. The product still converges, which lets a difficult factor be separated from the series that carries the cancellation.

## The Abel test

Let \(\sum a_n\) converge and let \(b_n\) be bounded and monotone. Then
\[
\sum a_n b_n
\]
converges. The factor \(b_n\) may have a nonzero limit, so the test is not limited to factors that tend to zero.

The proof uses summation by parts. The partial sums of \(\sum a_n\) are bounded because the series converges, and the monotone factor has bounded variation. The boundary terms and the remaining sum both stay controlled.

## Bounded monotone factors

A factor such as \(1/n\) or \(e^{-n}\) decreases to zero. A factor such as \(1+1/n\) decreases to 1, while \(3-1/n\) increases to 3. All of them are bounded and monotone, so all of them satisfy the hypothesis.

What matters is not the limit of \(b_n\) but the two properties. An unbounded factor such as \(n\) fails the hypothesis even when it is monotone. An oscillating factor such as \((-1)^n\) is bounded but not monotone.

## Checking the hypothesis

To apply the test, check the two conditions separately. First decide whether the factor stays inside a finite interval. Then decide whether it moves in one direction. A factor that passes both tests can be attached to any convergent series.

A factor that fails either condition needs a different argument. Abel's test is a sufficient condition, so a failure does not prove divergence. It only means this test cannot decide the question.

## Worked example

Take \(a_n=(-1)^{n-1}/n\), whose series converges by the alternating test, and \(b_n=2+1/n\), which is bounded between 2 and 3 and decreases to 2. Abel's test says \(\sum a_n b_n\) converges even though \(b_n\) does not tend to zero. The product series is
\[
\sum_{n\ge 1}(-1)^{n-1}\frac{2+1/n}{n}
=2\sum_{n\ge 1}\frac{(-1)^{n-1}}{n}+\sum_{n\ge 1}\frac{(-1)^{n-1}}{n^2}.
\]
Both pieces on the right converge, so the product converges, with value \(2\ln 2+\pi^2/12=1.386294+0.822467=2.208761\). The partial sums confirm the size: \(3\), \(1.75\), \(2.527778\), \(1.965278\), \(2.405278\), and by the tenth term \(2.109233\), closing on \(2.208761\) from both sides.

## Derivation

Write \(A_n=a_1+\cdots+a_n\), so \(A_n\to A\) because \(\sum a_n\) converges, and \(|A_n|\le M\) for every \(n\). Abel summation by parts gives, for \(N\ge 2\),
\[
\sum_{n=1}^{N}a_nb_n=A_Nb_N+\sum_{n=1}^{N-1}A_n(b_n-b_{n+1}).
\]
The first term tends to \(Ab\) because \(b_n\) is monotone and bounded, hence converges to some \(b\). For the sum, monotonicity makes every difference \(b_n-b_{n+1}\) nonnegative, and the sum telescopes:
\[
\sum_{n=1}^{N-1}|b_n-b_{n+1}|=b_1-b_N\le b_1-b.
\]
Therefore \(\sum_{n=1}^{\infty}A_n(b_n-b_{n+1})\) converges absolutely, bounded by \(M(b_1-b)\). Both terms have limits, so \(\sum a_nb_n\) converges. The factor \(b_n\) may tend to a nonzero limit; only boundedness and monotonicity are used.
