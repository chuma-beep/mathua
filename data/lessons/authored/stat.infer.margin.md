# The margin of error

## Half the interval's width

The margin of error is the critical value multiplied by the standard error, and it is half the width of the confidence interval. An interval is reported as the estimate plus or minus the margin, so the margin is the part that expresses uncertainty.

A larger margin means a less precise estimate, and it comes from a larger critical value or a larger standard error.

## The critical value

The critical value is chosen from the confidence level: about 2 for 95 percent and about 3 for 99 percent, with the exact values coming from the normal or t distribution. Choosing it is the step that decides the level of confidence the interval claims.

A higher confidence level needs a wider interval, so there is a trade between the certainty claimed and the precision offered.

## What it does not say

The margin of error assumes the sample was drawn without bias, and it says nothing about a sample that was not. A confidence interval from a biased sample is a precise answer to the wrong question, and no margin can repair it.

That is why a reported interval is always worth reading together with how the data was collected, and why the number alone is not the finding.

## Worked example

A survey of 100 people finds 60 in favour of a proposal. Compute the standard error, the 95 percent margin of error and the interval, then find the sample size that would halve the margin.

1. The sample proportion is \(0.6\).
2. The standard error is
\[
SE=\sqrt{\frac{0.6\cdot0.4}{100}}=\sqrt{0.0024}\approx0.0490.
\]
3. The 95 percent margin is
\[
1.96\cdot0.0490\approx0.096.
\]
4. The interval is \(0.6\pm0.096\), from \(0.504\) to \(0.696\).
5. Halving the margin requires four times the sample, about 400 people, because the standard error falls as \(1/\sqrt{n}\).

## Derivation

The margin of error is the half-width of a confidence interval,
\[
E=z^*\frac{\sigma}{\sqrt{n}},
\]
or with an estimated standard error in place of \(\sigma/\sqrt{n}\). The interval is estimate \(\pm E\), so its total width is \(2E\). Because \(E\) is proportional to \(1/\sqrt{n}\), reducing it by a factor \(k\) requires \(k^2\) times the sample. Solving for the sample size gives
\[
n=\left(\frac{z^*\sigma}{E}\right)^2,
\]
and for a proportion the conservative choice \(\sigma^2=p(1-p)\le1/4\) yields \(n\approx(z^*)^2/(4E^2)\). A higher confidence level raises \(z^*\) and therefore widens the margin, so precision and confidence trade against each other at fixed sample size.

### Common mistake

The margin of error covers sampling variability only. It says nothing about non-sampling errors such as a biased sampling frame, non-response or a badly worded question, and those can dominate the quoted number.
