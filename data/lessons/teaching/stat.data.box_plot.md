# Box plots and the five-number summary

A box plot displays a data set through five numbers: the minimum, the lower quartile, the median, the upper quartile and the maximum.

## The five-number summary

Order the data first. The median splits the data into two halves. The lower quartile $Q_1$ is the median of the lower half. The upper quartile $Q_3$ is the median of the upper half.

For $2, 4, 6, 8, 10, 12, 14$, the median is 8. The lower half is $2, 4, 6$, whose median is 4. The upper half is $10, 12, 14$, whose median is 12. The five-number summary is $2, 4, 8, 12, 14$.

The box runs from $Q_1$ to $Q_3$. The line inside the box marks the median. The whiskers reach the smallest and largest values that are not outliers.

## Quartiles and the interquartile range

The interquartile range is

$$IQR = Q_3 - Q_1.$$

It measures the spread of the middle half of the data. In the example, $IQR = 12 - 4 = 8$.

The IQR is resistant to extreme values because it ignores the lowest quarter and the highest quarter of the data.

## Outlier fences

A value is a potential outlier when it lies below

$$Q_1 - 1.5\,IQR$$

or above

$$Q_3 + 1.5\,IQR.$$

For the example, the fences are $4 - 12 = -8$ and $12 + 12 = 24$. A value of 30 would lie above the upper fence and would be plotted as a separate point.

Always report the rule you used. Different software packages sometimes compute quartiles in slightly different ways.

## Worked example

Construct the five-number summary and the outlier fences for
\[
3,\ 5,\ 7,\ 8,\ 9,\ 11,\ 13,\ 15,\ 40.
\]
Decide whether the largest value is an outlier and state where the whisker ends.

1. With nine ordered values the median is the fifth, \(9\).
2. The lower half is \(3,5,7,8\), whose median is \((5+7)/2=6=Q_1\).
3. The upper half is \(11,13,15,40\), whose median is \((13+15)/2=14=Q_3\).
4. The interquartile range is \(14-6=8\).
5. The fences are
\[
Q_1-1.5\,\mathrm{IQR}=6-12=-6,
\qquad
Q_3+1.5\,\mathrm{IQR}=14+12=26.
\]
6. The value \(40\) lies above \(26\), so it is plotted as an individual point, and the upper whisker ends at \(15\), the largest value inside the fence.

## Derivation

The box runs from \(Q_1\) to \(Q_3\) and therefore contains the middle half of the observations, a fraction that does not depend on the shape of the distribution. The fences extend one and a half box lengths beyond each quartile. For a normal distribution the quartiles sit at \(\mu\pm0.6745\sigma\), so the IQR is about \(1.349\sigma\) and the upper fence is at
\[
\mu+0.6745\sigma+1.5\cdot1.349\sigma\approx\mu+2.70\sigma.
\]
Only about 0.7 percent of a normal sample lies beyond that point, so the rule flags values that are unusual for a symmetric bell-shaped population without assuming one. The whisker stops at the most extreme observation still inside the fence, which keeps the drawn range equal to real data rather than to an arbitrary boundary.

### Common mistake

An outlier is not an error. The rule identifies values far from the bulk of the data, and the next step is to check the observation, not to delete it. A second mistake is to draw the whiskers to the fences themselves; the fence is a threshold, and the whisker ends at the last observation before it.
