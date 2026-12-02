# Quartiles

## Quartiles as medians of halves

The quartiles cut a sorted data set into four groups of about equal size. The lower quartile is the median of the lower half and the upper quartile the median of the upper half, so finding them is finding two medians rather than dividing the range.

The middle quartile is the median itself, which is why only two of the three quartiles are usually reported.

## Five-number summaries

The minimum, the lower quartile, the median, the upper quartile and the maximum together are the five-number summary, and they are what a box plot draws. The two quartiles give the box's edges and the median its line, with the extremes as the whiskers.

The summary describes a distribution's shape coarsely but honestly: where its middle sits, how wide that middle is, and how far the extremes reach.

## Reading them from a sorted list

The data must be sorted first, and the halves are split at the median. With an even count the halves are equal; with an odd count the median itself is excluded from both halves, which is the convention that keeps the quartiles symmetric.

Counting from the ends is a useful check: the lower quartile should have about a quarter of the values below it, and the upper quartile about three quarters.

## Worked example

Take the sorted sample of eight values

$$2,\ 4,\ 5,\ 7,\ 9,\ 11,\ 13,\ 15.$$

The median is the average of the fourth and fifth values, $(7+9)/2 = 8$. The lower half is $2, 4, 5, 7$ and its median is $(4+5)/2 = 4.5$; the upper half is $9, 11, 13, 15$ and its median is $(11+13)/2 = 12$. So $Q_1 = 4.5$, $Q_2 = 8$ and $Q_3 = 12$, with interquartile range $Q_3 - Q_1 = 7.5$.

About a quarter of the values lie below $4.5$ and about three quarters below $12$. The quartiles describe the middle half of the data, which is why they are resistant to the two extreme values at $2$ and $15$.

## Derivation

A quantile is defined by a proportion of the data at or below it. For $0 < q < 1$, a $q$-quantile is a value $x$ such that at least a proportion $q$ of the observations are at most $x$ and at least $1-q$ are at least $x$. The median is the case $q = 1/2$, the lower quartile $q = 1/4$ and the upper quartile $q = 3/4$.

For a sorted sample of size $n$, the median sits at position $(n+1)/2$ in the ordered list, interpolating between neighbours when that position is not an integer. The lower and upper quartiles are the medians of the two halves, with the median excluded from both halves when $n$ is odd so that the halves stay symmetric.

Different software interpolates quantiles differently, so the exact value of a quartile can shift slightly between tools. The definition above is the one used here: split at the median, then take the median of each half. Any reported quartile should name the convention when the sample is small, because the differences are visible at that size and negligible in large samples.
