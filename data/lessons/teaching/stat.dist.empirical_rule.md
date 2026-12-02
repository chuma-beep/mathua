# The empirical rule

For a roughly normal distribution, the empirical rule gives the share of observations within one, two and three standard deviations of the mean.

## The 68-95-99.7 rule

About 68 percent of observations lie within one standard deviation of the mean. About 95 percent lie within two standard deviations. About 99.7 percent lie within three.

The rule is a shorthand for the normal curve. It is not a theorem about every data set, and it works poorly for strongly skewed distributions.

## Intervals from the mean

If the mean is $\mu$ and the standard deviation is $\sigma$, the two-standard-deviation interval is

$$[\mu - 2\sigma,\ \mu + 2\sigma].$$

A value outside that interval is unusual for a normal distribution, though not impossible. The interval describes the middle of the distribution, not a guarantee about every observation.

## Applying the rule

In a normal sample of 1000 observations, about 680 should lie within one standard deviation and about 950 within two. These are expected counts, so the observed counts will vary.

Check the shape before using the rule. A histogram with a long tail or two peaks is not well described by a single normal curve.

## Worked example

Heights in a population are approximately normal with mean 170 cm and standard deviation 8 cm. Use the empirical rule to give intervals containing about 68, 95 and 99.7 percent of the population, and estimate how many of 2000 people fall above 186 cm.

1. One standard deviation gives \(170\pm8\), that is \(162\) to \(178\) cm, holding about 68 percent.
2. Two standard deviations give \(170\pm16\), that is \(154\) to \(186\) cm, holding about 95 percent.
3. Three standard deviations give \(170\pm24\), that is \(146\) to \(194\) cm, holding about 99.7 percent.
4. The value 186 is two standard deviations above the mean. About 5 percent lies outside the two-sigma interval, and symmetry puts about 2.5 percent in each tail, so roughly \(0.025\times2000=50\) people exceed 186 cm.

## Derivation

For a standard normal variable \(Z\), the rule follows from the distribution function:
\[
P(|Z|\le1)=2\Phi(1)-1\approx2(0.8413)-1=0.6827,
\]
\[
P(|Z|\le2)=2\Phi(2)-1\approx2(0.9772)-1=0.9545,
\]
\[
P(|Z|\le3)=2\Phi(3)-1\approx2(0.99865)-1=0.9973.
\]
For a general normal variable, standardise with \(Z=(X-\mu)/\sigma\); the event \(|X-\mu|\le k\sigma\) becomes \(|Z|\le k\), so the same proportions apply whatever the units. The numbers 68, 95 and 99.7 are rounded, and the exact values above are the ones to use when a calculation needs precision. The rule is a statement about the normal model, so it should be applied only after the shape has been checked.

### Common mistake

The rule is not a universal law of data. For a skewed distribution the proportion within one standard deviation can be far from 68 percent, and Chebyshev's inequality gives a much weaker bound that holds without any shape assumption.
