# The midrange

The midrange is the average of the smallest and largest observations, so it is the midpoint of the interval that the data span.

## The midpoint of the extremes

The midrange uses two numbers and ignores the rest. For minimum 12 and maximum 48 the midrange is \((12 + 48)/2 = 30\). Geometrically it is the centre of the range interval, so it is the value a uniform distribution would be centred on. It differs from the median unless the data are symmetric.

## Computing it

Add the minimum and the maximum and halve the sum. For the sample 3, 7, 8, 10 and 22 the extremes are 3 and 22, so the midrange is 12.5, while the mean is 10 and the median is 8. The gap is a warning that the upper extreme is pulling the midrange away from the bulk.

## Its limits

The midrange has a breakdown point of zero. Replacing one observation changes it arbitrarily, because the largest value is one of its two inputs, so its variance is poor and it is rarely used as a robust estimate of centre. It has one honest use, as a quick midpoint for a symmetric process, such as a tolerance band from 9.8 to 10.2 with midrange 10.0.

The statistic is a two-point summary; it should never be presented as though it used the whole sample.

## Worked example

For the sample \(3, 7, 8, 10, 22\) compute the midrange, the mean and the median. Then replace 22 by 220 and recompute the midrange to measure its sensitivity.

1. The extremes are 3 and 22, so the midrange is \((3+22)/2=12.5\).
2. The mean is \(50/5=10\) and the median is 8.
3. Replacing 22 by 220 gives the midrange \((3+220)/2=111.5\), a change of 99 from one observation.
4. The median stays at 8 and the mean rises to \(49.6\), so the midrange is by far the most sensitive of the three.

## Derivation

The midrange is the centre of the interval spanned by the data. For a uniform distribution on \([a,b]\) the mean is exactly \((a+b)/2\), so the midrange is unbiased there, and for a symmetric distribution it estimates the centre without needing the shape. Its weakness is structural: it is a function of the minimum and the maximum alone. In the influence-function sense its sensitivity to any single observation is unbounded, because one observation can be the maximum and can be moved without limit. Its breakdown point is therefore zero, the lowest possible. With \(n\) observations from a uniform law the expected range is \((n-1)/(n+1)(b-a)\), which shows that even in the favourable case the midrange must be corrected for sample size before it estimates the centre.

### Common mistake

The midrange is not a resistant statistic and is not a substitute for the median. It is also not the middle of the ordered sample: with an odd count the middle observation and the midpoint of the extremes generally differ, as the example shows, 8 against 12.5.
