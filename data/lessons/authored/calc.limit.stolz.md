# The Stolz-Cesaro theorem

The Stolz-Cesaro theorem is the discrete analogue of L'Hopital's rule. It replaces the limit of a ratio by the limit of the ratio of consecutive differences.

## The ratio

For \(a_n=n^{p}\) and \(b_n=n^{p+1}\), the difference ratio tends to \(p/(p+1)\). The theorem says the original ratio has the same limit.

## The exponent

If \(b_n=n^{k}\) grows and \(a_n=n^{k+1}\), the difference ratio tends to \(k+1\). The exponent of the numerator is one above the exponent of the denominator.

## The geometric case

For \(a_n=q^{n}\) and \(b_n=p^{n}\) with \(q<p\), the difference ratio tends to \(q/p\). The limit is the ratio of the two bases, not of the two values.

To check your understanding, form consecutive differences, compare the powers and divide the bases.

A ratio of sequences has the same limit as the ratio of their differences.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The Stolz-Cesaro theorem)

Let \((b_{n})\) be strictly increasing and unbounded, and suppose
\[
\lim_{n \to \infty} \frac{a_{n+1} - a_{n}}{b_{n+1} - b_{n}} = L
\]
in the extended reals. Then \(\lim_{n \to \infty} a_{n}/b_{n} = L\). A second form applies when both sequences tend to \(0\), \(b_{n}\) is strictly decreasing, and the same ratio limit exists.

## Proof

Take \(L\) finite and let \(\varepsilon > 0\). Choose \(N\) so that for \(n \ge N\) the ratio lies within \(\varepsilon\) of \(L\). For \(n > N\),
\[
a_{n} - a_{N} = \sum_{k=N}^{n-1} (a_{k+1} - a_{k}),
\]
and each increment is between \((L - \varepsilon)(b_{k+1} - b_{k})\) and \((L + \varepsilon)(b_{k+1} - b_{k})\). Summing the telescoping bounds gives
\[
(L - \varepsilon)(b_{n} - b_{N}) \le a_{n} - a_{N} \le (L + \varepsilon)(b_{n} - b_{N}).
\]
Divide by \(b_{n}\), which is positive and tends to infinity. The fixed terms \(a_{N}\) and \(b_{N}\) become negligible, so the quotient \(a_{n}/b_{n}\) lies eventually within \(2\varepsilon\) of \(L\). The cases \(L = \pm\infty\) follow from the same inequalities with a large or small bound in place of \(L \pm \varepsilon\).

## Worked example

Evaluate
\[
\lim_{n \to \infty} \frac{1 + 2 + \cdots + n}{n^{2}} .
\]
Take \(a_{n} = n(n+1)/2\) and \(b_{n} = n^{2}\). Then
\[
\frac{a_{n+1} - a_{n}}{b_{n+1} - b_{n}} = \frac{n+1}{(n+1)^{2} - n^{2}} = \frac{n+1}{2n+1} \to \frac{1}{2}.
\]
Stolz-Cesaro gives the same limit for \(a_{n}/b_{n}\), namely \(1/2\).

**Answer.** \(1/2\).

**Check.** The exact quotient is \(n(n+1)/(2n^{2}) = (1 + 1/n)/2\), which tends to \(1/2\), in agreement with the theorem.

### Common mistake

Stolz-Cesaro requires the denominator to be strictly monotone and unbounded in the first form. Applying it to \(a_{n} = (-1)^{n}\) and \(b_{n} = (-1)^{n}\) is invalid, because \(b_{n}\) is not monotone, and the ratio of differences does not determine the ratio of terms.
