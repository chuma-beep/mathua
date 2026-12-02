# Random permutations

A uniformly random permutation has a cycle structure described by the Stirling numbers and a typical number of cycles near \(\log n\).

## Cycles

The number of permutations of \(n\) elements with \(k\) cycles is the unsigned Stirling number of the first kind.

## Fixed points

The expected number of fixed points is one for every \(n\), and the count converges to a Poisson law.

## Longest cycle

The longest cycle has length about a constant fraction of \(n\), with a known limiting distribution.

To check your understanding, count permutations by cycles, use linearity and scale by n.

Random permutations are cycle structures with logarithmic cycle counts.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Fixed points and cycles)

For a uniformly random permutation of \(n\) elements, the expected number of
fixed points is 1 and the expected number of cycles is \(H_n\). The probability of
having no fixed point tends to \(1/e\):
\[
\Pr(\text{no fixed point}) = \frac{D_n}{n!} \to \frac1e,
\]
where \(D_n\) is the number of derangements.

## Proof

Write \(X=\sum_{i=1}^n I_i\), where \(I_i\) is the indicator that \(i\) is fixed.
Since \(\Pr(i\text{ fixed})=1/n\), linearity gives \(\mathbb{E}[X]=1\). For cycles,
count the \(k\)-cycles: there are \(\binom{n}{k}(k-1)!\) of them, each lying in
\((n-k)!\) permutations, so the expected number of \(k\)-cycles is
\[
\frac{\binom{n}{k}(k-1)!(n-k)!}{n!} = \frac1k.
\]
Summing over \(k=1,\dots,n\) gives \(H_n\). For derangements, inclusion-exclusion
over the events that a given point is fixed gives
\[
D_n = n!\sum_{j=0}^{n}\frac{(-1)^j}{j!},
\]
and the partial sums of \(e^{-1}\) converge to \(1/e\).

## Worked example

Take \(n=4\). The expected number of fixed points is 1 and the expected number of
cycles is
\[
H_4 = 1+\frac12+\frac13+\frac14 = 2.083333.
\]
The derangement count is
\[
D_4 = 24\left(1-1+\frac12-\frac16+\frac1{24}\right) = 24\cdot\frac{9}{24} = 9,
\]
so \(\Pr(\text{no fixed point})=9/24=0.375\).

**Answer.** \(0.375\), against the limit \(1/e=0.3679\).

**Check.** \(1-1+0.5-0.166667+0.041667=0.375\), and \(24\cdot 0.375=9\). The ratio
\(9/24\) is \(0.375\).

### Common mistake

An expectation of 1 fixed point does not mean a typical permutation has exactly
one. The fixed-point count is approximately Poisson\((1)\), so
\(\Pr(0)\approx\Pr(1)\approx0.368\); neither value is a majority. The mean is the
centre of the distribution, not its mode in any decisive sense.
