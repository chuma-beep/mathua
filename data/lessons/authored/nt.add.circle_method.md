# The circle method

The circle method converts a counting problem into an integral of an exponential sum over the unit circle. Near rational points the sum is large, and elsewhere it cancels.

## The integral

A representation count is the integral of a product of exponential sums. The integrand is periodic, so the integral can be split into arcs.

## Major and minor arcs

Arcs near rationals with small denominators contribute the main term. The remaining minor arcs are bounded by cancellation estimates.

## The singular series

The major-arc contribution factors into a product over primes. That product is the singular series, and it carries the arithmetic of the equation.

To check your understanding, write the exponential sum, choose small denominators and factor over primes.

The circle method is Fourier analysis on the circle, and the split between major and minor arcs is where the arithmetic separates from the analysis.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the circle-method shape of Goldbach counts)

Let $r(n)$ be the number of unordered representations of $n$ as a sum of two primes. Then
$$r(n)\ \sim\ 2\mathfrak S(n)\,\frac{n}{(\log n)^2},\qquad \mathfrak S(n)=\prod_{p\mid n}\frac{p-1}{p-2}\prod_{p\nmid n}\left(1-\frac{1}{(p-1)^2}\right),$$
with the product over odd primes, so $r(n)$ grows like $n/(\log n)^2$ up to the singular series.

## Proof sketch

Write $r(n)=\sum_{p\le n}\mathbf 1_{\{n-p\text{ prime}\}}$ and detect primality with the von Mangoldt weight through the identity $\sum_{d\mid m}\Lambda(d)=\log m$. The resulting exponential sum $\sum_{p}e^{2\pi ip\alpha}$ is split on the circle of $\alpha$ into major arcs near rationals with small denominator (where the sum is large and computable) and minor arcs (where it is small by Weyl/von Mangoldt estimates). The major arcs contribute $n/(\log n)^2$ times the product of local densities, which is exactly $\mathfrak S(n)$.

## Worked example

Estimate $r(100)$.

**Step 1.** Compute $n/(\log n)^2=100/(4.60517)^2=100/21.208=4.715$.

**Step 2.** Compute the singular series. Here $100=2^2\cdot5^2$, so the factor for $p=5$ is $(5-1)/(5-2)=4/3$, while the global product $\prod_{p>2}(1-(p-1)^{-2})\approx0.6601$ with the $5$-factor removed and replaced, giving $\mathfrak S(100)\approx1.32$.

**Step 3.** Multiply: the factor $2$ in the asymptotic counts ordered pairs, so the prediction is $2\cdot1.32\cdot4.715\approx12.4$ ordered, that is $6.2$ unordered.

**Answer.** About $6$ unordered representations, matching the true count $6$: $3+97$, $11+89$, $17+83$, $29+71$, $41+59$, $47+53$.

**Check.** The listed representations are six, and each is a genuine pair of primes summing to 100.

### Common mistake

Treating the asymptotic as exact for small $n$, or forgetting the singular series and predicting $n/(\log n)^2$ alone, which underestimates by the local density factor.
