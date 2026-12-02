# Levels of measurement

A variable's level of measurement says which comparisons and summaries are meaningful. The four levels are nominal, ordinal, interval and ratio.

## Nominal and ordinal variables

A nominal variable only names a category. Eye colour, country of birth and favourite sport are nominal. The values can be counted, but they cannot be ordered.

An ordinal variable has a meaningful order. A satisfaction rating from poor to excellent is ordinal. The order matters, but the distance between neighbouring categories need not be equal.

## Interval and ratio variables

An interval variable has equal distances between values but no true zero. Temperature in degrees Celsius is interval: the difference between 10 and 20 equals the difference between 20 and 30, but 20 degrees is not twice as warm as 10 degrees.

A ratio variable has equal distances and a true zero. Height, mass and income are ratio variables. A mass of 20 kilograms is twice a mass of 10 kilograms because zero kilograms means no mass.

## Choosing an appropriate summary

Counts and modes suit nominal data. Medians suit ordinal data. Means and standard deviations suit interval or ratio data when the distribution is not badly skewed.

Ratios of values are meaningful only at the ratio level. Saying one Celsius temperature is twice another is not meaningful, even though both numbers are valid temperatures.

## Worked example

A data set records the finish order of a race and each runner's time. State the level of measurement of each variable and explain which comparisons are legitimate for a temperature of \(10\) degrees Celsius and \(20\) degrees Celsius.

1. Finish order is ordinal: first, second and third are ordered, but the gap between first and second need not equal the gap between second and third.
2. Time in seconds is ratio: it has a true zero and equal intervals, so 40 seconds is twice 20 seconds.
3. Temperature in degrees Celsius is interval: \(20-10=10\) degrees is the same difference as \(30-20\), but \(20\) degrees is not twice as warm as \(10\) degrees, because \(0\) degrees is an arbitrary point.
4. On the Kelvin scale, which has a true zero, the ratio statement becomes meaningful.

## Derivation

Each level is defined by the transformations that leave the structure intact. Nominal labels admit any one-to-one relabelling, so only counts and the mode are meaningful. Ordinal labels admit any strictly increasing transformation, so order and the median survive, but sums and means do not. Interval scales admit transformations \(x\mapsto ax+b\) with \(a>0\), which preserve differences, so means and standard deviations are meaningful while ratios are not. Ratio scales admit only \(x\mapsto ax\), which preserve ratios as well. A statistic is legitimate at a level exactly when it is unchanged by every transformation that level allows; the mean of nominal labels, for instance, changes under relabelling and therefore has no meaning.

### Common mistake

Coding categories as numbers, such as assigning 1 to "small", 2 to "medium" and 3 to "large", does not turn an ordinal variable into an interval one. The mean of such codes depends on the arbitrary spacing, while the median does not.
