# The mean absolute deviation

## Distance from the mean

The mean absolute deviation is the average distance between a data value and the mean, with the signs discarded. Each value's distance from the mean is taken, the distances are added, and the total is divided by the count.

A small value means the data sits close to its mean and a large one means it is spread out, which is the same thing the standard deviation says in different units.

## Why absolute values

Squaring the distances, as the variance does, gives extra weight to the values far from the mean, so an outlier moves the standard deviation much more than it moves the mean absolute deviation. Taking the absolute value instead treats every distance in proportion to its size.

The trade is that absolute values are harder to work with algebraically, which is why the standard deviation is the usual choice and this one is preferred when robustness matters.

## Comparing with the standard deviation

The two measures always rank data sets the same way on average but not always on the same pair, and neither is wrong. The mean absolute deviation is in the data's own units, so it is easier to read; the standard deviation has the algebra that statistics needs.

Both are useful, and a data set's spread is worth describing with one of them rather than only with a range, since a range depends on two values and ignores the rest.

## Worked example

The eight values $2, 4, 4, 4, 5, 5, 7, 9$ have mean $40/8 = 5$. The absolute deviations are

$$3,\ 1,\ 1,\ 1,\ 0,\ 0,\ 2,\ 4,$$

which sum to $12$. The mean absolute deviation is therefore $12/8 = 1.5$.

The sample standard deviation of the same data is $\sqrt{32/7} = 2.14$, noticeably larger because the value $9$ contributes $16$ to the sum of squares but only $4$ to the sum of absolute deviations. The two measures agree on the ordering of these data but not on the size of the spread.

## Derivation

The mean absolute deviation about a centre $c$ is

$$\operatorname{MAD}(c) = \frac{1}{n}\sum_{i=1}^{n}|x_i - c|.$$

As a function of $c$, this is piecewise linear and convex. Its derivative, where it exists, is

$$\frac{1}{n}\left(\#\{x_i < c\} - \#\{x_i > c\}\right),$$

which changes sign at the median. So the median, not the mean, minimises the sum of absolute deviations. The definition using the mean is a descriptive measure of spread; least-absolute-deviations regression uses the median-centred version.

The mean absolute deviation is bounded above by the standard deviation: by the Cauchy-Schwarz inequality or Jensen's inequality, $\frac{1}{n}\sum|x_i - \bar{x}| \le \sqrt{\frac{1}{n}\sum(x_i-\bar{x})^2}$. Equality holds only when all absolute deviations are equal.

A median-centred MAD is robust, with a breakdown point of $50\%$. For normal data its expected value is $0.6745\sigma$, so multiplying by $1.4826$ puts it on the standard deviation scale. That scaled version is the usual basis for a robust z-score.
