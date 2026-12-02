# The interquartile range

## The middle half

The interquartile range is the distance between the upper and lower quartiles, so it measures the spread of the middle half of the data. Half the values lie within it: the quarter below the median and the quarter above.

Because it ignores the top and bottom quarters entirely, one extreme value does not change it.

## Splitting at the median

The lower quartile is the median of the values below the median, and the upper quartile is the median of the values above it. So the interquartile range is two medians and a subtraction, and no summing is involved.

The method is worth stating explicitly because the exact half to take depends on whether the count is even or odd, and different conventions exist for the odd case.

## Why it resists outliers

A single very large value moves the maximum and the mean but leaves the quartiles where they were, since it lands in the top quarter and does not change which values are in the middle. That is why it is reported beside the median rather than beside the mean.

For a distribution with a long tail, the median and interquartile range describe the typical value and its spread better than the mean and standard deviation do.

## Worked example

The sorted sample

$$1,\ 3,\ 4,\ 6,\ 8,\ 10,\ 11,\ 13$$

has median $(6+8)/2 = 7$. The lower half is $1,3,4,6$ with median $3.5$, and the upper half is $8,10,11,13$ with median $10.5$. Therefore

$$IQR = Q_3 - Q_1 = 10.5 - 3.5 = 7.$$

The middle half of the data spans seven units. The full range is $13 - 1 = 12$, so the middle half occupies a little over half of the range here.

The box-plot fences are $Q_1 - 1.5\,IQR = 3.5 - 10.5 = -7$ and $Q_3 + 1.5\,IQR = 10.5 + 10.5 = 21$, so no value in this sample is flagged.

## Derivation

The quartiles split the ordered data by position. For a sample of size $n$ the median sits at position $(n+1)/2$, and the lower and upper quartiles are the medians of the two halves, excluding the median itself when $n$ is odd. The interquartile range is their difference, so it depends on the order of the values, not on their sizes beyond the middle.

Because it discards the outer quarters entirely, the IQR has a breakdown point of $25\%$: replacing up to a quarter of the observations with arbitrarily large values cannot move it past the remaining quartile positions. The standard deviation has breakdown point zero, since one extreme value can make it arbitrarily large.

For a normal distribution, $Q_1 = \mu - 0.6745\sigma$ and $Q_3 = \mu + 0.6745\sigma$, so

$$IQR = 1.349\sigma, \qquad \sigma \approx \frac{IQR}{1.349}.$$

The $1.5\,IQR$ fence sits about $2.7$ standard deviations from the mean under normality, which is why it flags roughly $0.7\%$ of normal observations. That calibration is a convention for screening, not a test.
