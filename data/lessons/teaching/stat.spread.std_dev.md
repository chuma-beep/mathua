# Standard deviation

Standard deviation measures how far a data set typically sits from its mean. It is the square root of variance, so it is in the same units as the data.

## Standard deviation as a distance

For a population of $N$ values with mean $\mu$, the standard deviation is

$$\sigma = \sqrt{\frac{1}{N}\sum_{i=1}^{N}(x_i-\mu)^2}.$$

Each term is a squared distance from the mean. Dividing by $N$ averages those squared distances. The square root returns the answer to the original units.

A small standard deviation means the values cluster near the mean. A large one means they spread farther away.

## Computing population and sample spread

The population variance of $2, 2, 8, 8$ is 9, because each value is 3 from the mean 5. The population standard deviation is $\sqrt{9}=3$.

For a sample of $n$ values, the sample variance divides the squared deviations by $n-1$ rather than $n$. The sample standard deviation is the square root of that quantity.

The denominator $n-1$ corrects the tendency of a sample to underestimate the spread of the population it came from.

## Comparing distributions

Two data sets can have the same mean and different standard deviations. The set $48, 49, 50, 51, 52$ is tight around 50. The set $30, 40, 50, 60, 70$ has the same centre but a much larger standard deviation.

When you compare spread, compare standard deviations only when the units and the means are comparable. A standard deviation of 5 means something different for incomes in dollars than for heights in centimetres.

## Worked example

The five values $3, 4, 7, 9, 12$ have mean $35/5 = 7$. The deviations are $-4, -3, 0, 2, 5$, whose squares sum to

$$16 + 9 + 0 + 4 + 25 = 54.$$

The sample variance is $54/(5-1) = 13.5$ and the sample standard deviation is $\sqrt{13.5} = 3.67$. Treating the five values as a population instead gives variance $54/5 = 10.8$ and standard deviation $3.29$. The sample value is larger because dividing by $n-1$ corrects the downward bias of deviations measured from the sample mean.

## Derivation

The sample variance is

$$s^2 = \frac{1}{n-1}\sum_{i=1}^{n}(x_i - \bar{x})^2.$$

Write each deviation from the sample mean as a deviation from the population mean plus the gap between the two means:

$$x_i - \bar{x} = (x_i - \mu) - (\bar{x} - \mu).$$

Squaring and summing, the cross term vanishes because $\sum_i (x_i - \mu) = n(\bar{x} - \mu)$, leaving

$$\sum_i (x_i - \bar{x})^2 = \sum_i (x_i - \mu)^2 - n(\bar{x} - \mu)^2.$$

Taking expectations and using $E[(x_i-\mu)^2] = \sigma^2$ and $E[(\bar{x}-\mu)^2] = \sigma^2/n$,

$$E\left[\sum_i (x_i-\bar{x})^2\right] = n\sigma^2 - n\frac{\sigma^2}{n} = (n-1)\sigma^2,$$

so dividing by $n-1$ is unbiased. Dividing by $n$ would underestimate $\sigma^2$ on average.

The standard deviation is the square root of the variance, which returns the measure to the units of the data. It is not linear: $\operatorname{sd}(aX+b) = |a|\operatorname{sd}(X)$, so shifting does not change spread and scaling multiplies it by the absolute factor. For independent variables the variances add, which is why the standard deviation of a sum grows like the square root of the number of terms.
