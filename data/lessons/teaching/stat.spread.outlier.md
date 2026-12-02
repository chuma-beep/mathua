# Detecting outliers

An outlier is a value that lies far from the rest of the data. It may be a genuine extreme observation or a recording error, so detection is not the same as deletion.

## What an outlier is

There is no universal cutoff. A value can be unusual in one data set and ordinary in another. Always compare a suspect value with the spread and context of the other observations.

An outlier can change the mean and standard deviation substantially. The median and interquartile range are more resistant to extreme values.

## The interquartile range fence

Order the data and find the first quartile $Q_1$ and third quartile $Q_3$. The interquartile range is

$$IQR = Q_3 - Q_1.$$

The lower fence is $Q_1 - 1.5\,IQR$ and the upper fence is $Q_3 + 1.5\,IQR$. Values outside the fences are flagged as potential outliers.

## Deciding what to do

Do not delete a value just because it is outside a fence. First check the measurement and the context. A genuine extreme observation may be the most informative part of the data.

If a value is removed or corrected, report the decision and show the analysis with and without it when the conclusion changes.

## Worked example

The sorted sample

$$3,\ 5,\ 7,\ 8,\ 10,\ 12,\ 15,\ 40$$

has median $(8+10)/2 = 9$. The lower half is $3,5,7,8$ with median $6$, and the upper half is $10,12,15,40$ with median $13.5$. Hence

$$IQR = 13.5 - 6 = 7.5,$$

and the fences are

$$6 - 1.5(7.5) = -5.25, \qquad 13.5 + 1.5(7.5) = 24.75.$$

The value $40$ lies above the upper fence, so it is flagged. The value $15$ is inside the fence and is not flagged, even though it is the second largest.

Flagging is not a verdict. Before removing $40$, check whether it is a recording error, a different population, or a genuine extreme case. If it is genuine, it may be the most informative observation in the sample.

## Derivation

The fences come from the quartiles and the interquartile range:

$$\text{lower} = Q_1 - 1.5\,IQR, \qquad \text{upper} = Q_3 + 1.5\,IQR.$$

For normal data the quartiles sit at $\mu \pm 0.6745\sigma$ and $IQR = 1.349\sigma$, so each fence is about $2.7\sigma$ from the mean and the two-sided tail probability is roughly $0.7\%$. The rule therefore flags a small, fixed fraction of well-behaved data and is not evidence of contamination by itself.

The rule also has failure modes. Masking occurs when several extreme values inflate the quartiles enough to hide one another. Swamping occurs when a single extreme value pulls a quartile far enough to flag ordinary points. A robust alternative uses the median and the median absolute deviation:

$$M_i = \frac{0.6745\,(x_i - \text{median})}{\operatorname{MAD}},$$

with $|M_i| > 3.5$ as a common screening cutoff. Neither rule replaces looking at the data.
