# The Kaplan-Meier estimator

The Kaplan-Meier estimator estimates a survival curve from censored data.

## Compute a survival step

At each event time multiply the current survival probability by one minus events over at-risk. Censored observations leave the curve unchanged at their time. The result is a step function.

## Account for censoring

A censored observation is removed from the risk set after its censoring time. It does not count as an event. This is why censoring reduces the at-risk denominator without lowering the curve directly.

## Find the median survival

The median is the first time the curve reaches one half. If the curve never reaches one half the median is not estimable. The median is read from the step plot.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

Six subjects have observed times 2, 3, 3, 5, 6 and 8. The subject at 6 is censored; the others are events. Compute the Kaplan-Meier curve at each event time and find the median survival time.

1. At \(t=2\), six subjects are at risk and one event occurs:
\[
S(2)=\frac{6-1}{6}=\frac56\approx0.8333.
\]
2. At \(t=3\), five are at risk and two events occur:
\[
S(3)=S(2)\cdot\frac{5-2}{5}=\frac56\cdot\frac35=0.5.
\]
3. At \(t=5\), three are at risk and one event occurs:
\[
S(5)=0.5\cdot\frac{3-1}{3}=0.3333.
\]
4. At \(t=6\) the subject is censored, so the curve does not step; the risk set falls from three to two.
5. At \(t=8\), one subject is at risk and one event occurs:
\[
S(8)=0.3333\cdot\frac{1-1}{1}=0.
\]
6. The curve first reaches one half at \(t=3\), so the median survival time is 3.

## Derivation

The product-limit estimator multiplies conditional survival probabilities at the event times:
\[
\hat{S}(t)=\prod_{t_i\le t}\left(1-\frac{d_i}{n_i}\right),
\]
where \(d_i\) is the number of events at \(t_i\) and \(n_i\) the number at risk just before \(t_i\). Each factor estimates the probability of surviving past \(t_i\) given survival to that point. Censoring enters only through the risk set: a censored subject contributes information up to the censoring time and is then removed, which is why the factor at a censoring time is absent. The estimator is a step function that changes only at event times, and it reduces to the empirical survival fraction when there is no censoring. Its variance is usually estimated by Greenwood's formula, and the median is the smallest time at which the curve reaches or falls below one half.

### Common mistake

A censored observation is not an event and must not be counted as a death or a failure. It also must not be dropped from the earlier risk sets, because the subject was observed and at risk up to the censoring time.
