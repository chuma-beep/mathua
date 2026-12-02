# Balls into bins

Balls into bins asks how full the fullest bin becomes when balls are thrown independently and uniformly.

## Maximum load

With \(n\) balls and \(n\) bins the maximum load is about \(\log n/\log\log n\) with high probability.

## Two choices

Giving each ball two random choices and placing it in the lighter bin reduces the maximum load to about \(\log\log n\).

## Concentration

The maximum load concentrates because each bin's load is a sum of independent indicators.

To check your understanding, throw n balls, sample two bins and write a bin load.

Random placement leaves a logarithmically full bin, and two choices almost flatten it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Maximum load)

Let \(n\) balls be thrown independently and uniformly into \(n\) bins, and let
\(L_n\) be the largest load. For all large \(n\),
\[
\Pr\left(L_n \ge \frac{3\log n}{\log\log n}\right) \le \frac{1}{\sqrt n}.
\]
So the maximum load is \(O(\log n/\log\log n)\) with high probability, while the
average load is exactly 1.

## Proof

Fix one bin. Its load \(X\) is binomial with parameters \(n\) and \(1/n\). The
Chernoff bound for a binomial variable gives, for every integer \(k\ge 1\),
\[
\Pr(X\ge k) \le \left(\frac{e}{k}\right)^{k}.
\]
Put \(k=3\log n/\log\log n\). Then
\[
\log k = \log 3 + \log\log n - \log\log\log n,
\]
so for large \(n\), \(1-\log k \le -\tfrac12\log\log n\). Hence
\[
k\,(1-\log k) \le \frac{3\log n}{\log\log n}\cdot\left(-\tfrac12\log\log n\right)
= -\tfrac32\log n,
\]
and therefore \(\Pr(X\ge k)\le n^{-3/2}\). A union bound over the \(n\) bins gives
\(\Pr(L_n\ge k)\le n\cdot n^{-3/2}=n^{-1/2}\), which tends to 0.

## Worked example

Take \(n=100\) balls and \(n=100\) bins and estimate the expected number of bins
that carry at least four balls.

For one bin the load is approximately Poisson with mean \(1\). Then
\[
\Pr(X\ge 4) = 1 - e^{-1}\left(1 + 1 + \frac{1}{2} + \frac{1}{6}\right)
= 1 - 0.367879\cdot\frac{8}{3} = 0.01899.
\]
Linearity of expectation over the 100 bins gives \(100\cdot 0.01899 = 1.899\).

**Answer.** About \(1.90\) bins carry four or more balls, so the worst bin holds about four
balls even though the average is one.

**Check.** \(e^{-1}\cdot 8/3 = 0.367879\cdot 2.666667 = 0.981011\), so the tail is
\(0.018989\) and \(100\) times that is \(1.899\).

### Common mistake

The maximum load is not close to the average load. There are \(n\) bins and each
one is a separate candidate for a large deviation, so the largest of \(n\) binomial
loads sits far above the mean. Reading the maximum as "about \(1\)" confuses the
typical bin with the worst bin.
