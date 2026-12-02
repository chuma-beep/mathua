# Confidence procedures

A confidence interval is a random range that covers the parameter with a stated long-run frequency.

## Definition

A \(1-\alpha\) interval covers the parameter with probability \(1-\alpha\) under repeated sampling, before the data are seen.

## Construction

Pivotal quantities, such as the standardised sample mean, give intervals by inverting a probability statement.

## Interpretation

After the data are observed the interval either covers the parameter or does not; the confidence is a property of the procedure.

To check your understanding, fix the coverage level, find a pivot and condition on the data.

Confidence is a property of the procedure, not of one interval.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the exact t interval)

Let \(X_1,\dots,X_n\) be independent \(N(\mu,\sigma^{2})\) with both parameters unknown, and let \(\bar X\) and \(S^{2}\) be the sample mean and unbiased sample variance. Then
\[
\frac{\bar X-\mu}{S/\sqrt n}\sim t_{n-1},
\]
so the interval
\[
\bar X\pm t_{n-1,1-\alpha/2}\frac{S}{\sqrt n}
\]
has coverage exactly \(1-\alpha\).

## Proof

The sample mean satisfies \(\bar X\sim N(\mu,\sigma^{2}/n)\), so
\[
Z=\frac{\bar X-\mu}{\sigma/\sqrt n}\sim N(0,1).
\]
The unbiased variance satisfies \((n-1)S^{2}/\sigma^{2}\sim\chi^{2}_{n-1}\), and the sample mean and sample variance of a normal sample are independent. Hence
\[
T=\frac{Z}{\sqrt{\frac{(n-1)S^{2}/\sigma^{2}}{n-1}}}
=\frac{\bar X-\mu}{S/\sqrt n}
\]
is a standard normal divided by the square root of an independent chi-square over its degrees of freedom, which is the definition of \(t_{n-1}\). The quantile statement \(P(|T|\le t_{n-1,1-\alpha/2})=1-\alpha\), rearranged for \(\mu\), gives the interval.

## Worked example

A normal sample has \(n=16\), \(\bar x=10\) and \(s=2\). Construct the \(95\%\) confidence interval for \(\mu\).

The degrees of freedom are \(15\), and the \(97.5\%\) quantile is \(t_{15,0.975}=2.131\). The standard error is
\[
\frac{s}{\sqrt n}=\frac{2}{4}=0.5,
\]
so the half-width is \(2.131(0.5)=1.0655\). The interval is
\[
10\pm1.0655=(8.9345,\;11.0655).

**Answer.** \((8.9345,\;11.0655)\) at \(95\%\) confidence.

**Check.** The interval is centred on \(\bar x\) and symmetric. Its width is \(2(1.0655)=2.131\), which is \(t\) times the standard error doubled. Using the normal quantile \(1.96\) instead would give a slightly narrower interval and understate the uncertainty from estimating \(\sigma\).

### Common mistake

After the data are observed there is no probability that \(\mu\) lies in this particular interval. The parameter is fixed and the interval is fixed; the \(95\%\) refers to the long-run proportion of intervals produced by this procedure that cover \(\mu\). The correct statement is about the procedure, not about the realised numbers.
